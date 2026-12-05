package growatt_web

import (
 "encoding/json"
 "io"
 "log/slog"
 "net/http"
 "net/url"
 "os"
 "sort"
 "strings"
 "time"
)

func electricalKeys(m map[string]json.RawMessage) []string {
 keys := make([]string,0,len(m))
 for k := range m {
  // Only log field names from known schema, never dynamic identifiers.
  switch strings.ToLower(k) {
  case "code","message","data","batterylist","vbat","ibat","soc","index","chargepower","dischargepower","batpower","batterystatus","activepower","pac","ppv","status","priority","vac1","vac2","vac3","utctime","payloadpower","reveractivepower","serialnum":
   keys=append(keys,k)
  default:
   keys=append(keys,"<other>")
  }
 }
 sort.Strings(keys)
 return keys
}

func (c *Client) GetBatteryElectrical(serial string,count int)(*float64,*float64){
 token:=strings.TrimSpace(os.Getenv("GROWATT_V4_TOKEN"))
 if token=="" || count!=1{return nil,nil}
 form:=url.Values{"deviceSn":{serial},"deviceType":{"noah"}}
 req,err:=http.NewRequest(http.MethodPost,strings.TrimRight(c.serverUrl,"/")+"/v4/new-api/queryDfcData?"+form.Encode(),nil)
 if err!=nil || req.URL.Scheme!="https"{return nil,nil}
 req.Header.Set("token",token)
 client:=http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 resp,err:=client.Do(req)
 if err!=nil{slog.Warn("battery electrical request failed");return nil,nil}
 defer resp.Body.Close()
 var envelope map[string]json.RawMessage
 if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&envelope)!=nil {
  slog.Warn("battery electrical invalid response","http_status",resp.StatusCode)
  return nil,nil
 }
 var code *int
 _=json.Unmarshal(envelope["code"],&code)
 var message string
 _=json.Unmarshal(envelope["message"],&message)
 // Do not log arbitrary server text, which could contain credentials.
 switch message {
 case "SUCCESSFUL_OPERATION","INVALID_TOKEN","TOKEN_EXPIRED","NO_PERMISSION","PARAMETER_ERROR","": 
 default: message="<unrecognized message>"
 }
 var data map[string]json.RawMessage
 _=json.Unmarshal(envelope["data"],&data)
 var batteries []map[string]json.RawMessage
 _=json.Unmarshal(data["batteryList"],&batteries)
 attrs:=[]any{"http_status",resp.StatusCode,"api_code",code,"api_message",message,"response_fields",electricalKeys(envelope),"data_null",data==nil,"data_fields",electricalKeys(data),"battery_count",len(batteries)}
 if len(batteries)==1 {attrs=append(attrs,"battery_fields",electricalKeys(batteries[0]))}
 if resp.StatusCode!=200 || code==nil || *code!=0 || len(batteries)!=1 {
  slog.Info("battery electrical API diagnostic",attrs...)
  return nil,nil
 }
 var voltage,current *float64
 _=json.Unmarshal(batteries[0]["vbat"],&voltage)
 _=json.Unmarshal(batteries[0]["ibat"],&current)
 if voltage!=nil && *voltage<=0{voltage=nil}
 attrs=append(attrs,"battery_voltage",voltage,"battery_current",current)
 slog.Info("battery electrical API diagnostic",attrs...)
 return voltage,current
}
