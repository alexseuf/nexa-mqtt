package growatt_web

import (
 "encoding/json"
 "fmt"
 "net/url"
 "regexp"
 "time"
 "os"
 "sync"
 "log/slog"
)

var probeMu sync.Mutex
var probeLast = map[string]time.Time{}
var energyField = regexp.MustCompile("(?i)(energy|eac|epv|kwh|capacity|cycle|charge|discharge|coulomb|ampHour|battery.*(volt|curr|soc)|household|ctSelfPower|^pac$|^ppv$|^time$)")
var privateField = regexp.MustCompile("(?i)(serial|sn$|password|token|account|user|name|address|email|phone|key|secret)")
func collectEnergyFields(data any, path string, fields map[string][]any) {
 switch v:=data.(type) {
 case map[string]any:
  for k,x:=range v {
   if privateField.MatchString(k) { continue }
   next:=k; if path!="" { next=path+"."+k }
   switch x.(type) {
   case map[string]any, []any: collectEnergyFields(x,next,fields)
   case float64, nil, bool: if energyField.MatchString(k) { fields[next]=append(fields[next],x) }
   case string: s:=x.(string); if energyField.MatchString(k) && len(s)<=40 && regexp.MustCompile("^[0-9 .:+-]+$").MatchString(s) { fields[next]=append(fields[next],s) }
   }
  }
 case []any:
  for _,x:=range v { collectEnergyFields(x,path+"[]",fields) }
 }
}

// Optional diagnostics use only established read endpoints and the existing session.
func (c *Client) energyProbe(plantID int, serial string) {
 if os.Getenv("NEXA_ENERGY_PROBE")!="1" {return}
 probeMu.Lock()
 if time.Since(probeLast[serial])<5*time.Minute {probeMu.Unlock();return}
 probeLast[serial]=time.Now()
 probeMu.Unlock()
 p:=fmt.Sprintf("%d",plantID)
 day:=time.Now().Format("2006-01-02")
 requests:=[]struct{path string; form url.Values}{
 {"/device/getNoahList",url.Values{"plantId":{p},"deviceSn":{serial},"currPage":{"1"}}},
 {"/device/getNoahHistory",url.Values{"deviceSn":{serial},"start":{"0"},"startDate":{day},"endDate":{day}}},
 {"/panel/noah/getNoahStatusData?plantId="+p,url.Values{"deviceSn":{serial}}},
 {"/panel/noah/getNoahTotalData?plantId="+p,url.Values{"deviceSn":{serial}}},
 }
 out:=map[string]any{}
 for i,req:=range requests {
  var raw json.RawMessage
  if err:=c.client.postForm(c.serverUrl+req.path,req.form,&raw);err!=nil {out[fmt.Sprint(i)]=map[string]any{"error":"read failed"};continue}
  var data any
  if err:=json.Unmarshal(raw,&data);err!=nil {out[fmt.Sprint(i)]=map[string]any{"error":"invalid JSON"};continue}
  fields:=map[string][]any{}
  collectEnergyFields(data,"",fields)
  out[fmt.Sprint(i)]=fields
 }
 b,err:=json.Marshal(map[string]any{"sample_time":time.Now().Format(time.RFC3339),"endpoints":out})
 if err!=nil{return}
 file,err:=os.OpenFile("/data/nexa-energy-probe.jsonl",os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600)
 if err!=nil{slog.Warn("energy probe file unavailable");return}
 defer file.Close()
 if _,err=file.Write(append(b,'\n'));err!=nil{slog.Warn("energy probe write failed");return}
 slog.Info("energy probe sample saved","endpoint_count",len(out))
}
