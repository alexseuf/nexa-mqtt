package growatt_web
import ("encoding/json";"net/http";"net/url";"os";"strings";"time";"log/slog")
func (c *Client) GetBatteryElectrical(serial string,count int)(*float64,*float64){
 token:=strings.TrimSpace(os.Getenv("GROWATT_V4_TOKEN"))
 if token=="" || count!=1{return nil,nil}
 form:=url.Values{"deviceSn":{serial},"deviceType":{"noah"}}
 req,err:=http.NewRequest(http.MethodPost,strings.TrimRight(c.serverUrl,"/")+"/v4/new-api/queryDfcData?"+form.Encode(),nil)
 if err!=nil || req.URL.Scheme!="https"{return nil,nil}
 req.Header.Set("token",token)
 client:=http.Client{Timeout:8*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 resp,err:=client.Do(req)
 if err!=nil{slog.Debug("battery electrical request failed");return nil,nil}
 defer resp.Body.Close()
 if resp.StatusCode!=200{return nil,nil}
 var result struct{Code *int;Data *struct{BatteryList []struct{Vbat *float64;Ibat *float64}}}
 if json.NewDecoder(resp.Body).Decode(&result)!=nil || result.Code==nil || *result.Code!=0 || result.Data==nil || len(result.Data.BatteryList)!=1{slog.Debug("battery electrical data unavailable");return nil,nil}
 b:=result.Data.BatteryList[0]
 if b.Vbat!=nil && *b.Vbat<=0{b.Vbat=nil}
 return b.Vbat,b.Ibat
}
