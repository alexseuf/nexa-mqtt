package growatt_web

import (
 "encoding/json"
 "io"
 "log/slog"
 "net/http"
 "net/url"
 "os"
 "strings"
 "sync"
 "time"
)

var v4ProbeMu sync.Mutex
var v4ProbeLast = map[string]time.Time{}
var v4EnergyCache = map[string]*v4CachedEnergy{}
var v4ProbeRunning = map[string]bool{}

// Read-only shadow probe. Never changes the primary API; publishes separate diagnostic values.
func v4Compare(serial string, web map[string]float64, publish func(map[string]any)) {
 token := strings.TrimSpace(os.Getenv("GROWATT_V4_TOKEN"))
 if token == "" { return }
 v4ProbeMu.Lock()
 if v4ProbeRunning[serial] || time.Since(v4ProbeLast[serial]) < 5*time.Minute { v4ProbeMu.Unlock(); return }
 v4ProbeLast[serial] = time.Now()
 v4ProbeRunning[serial] = true
 v4ProbeMu.Unlock()
 go func() {
  defer func(){ v4ProbeMu.Lock(); delete(v4ProbeRunning,serial); v4ProbeMu.Unlock() }()
  values := map[string]any{}
  successes := 0
  var sampleTime time.Time
  client := http.Client{Timeout: 8*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
  for _, endpoint := range []string{"queryLastData","readPower","queryDeviceInfo"} {
   start := time.Now()
   q := url.Values{"deviceSn": {serial}, "deviceType": {"noah"}}
   req, err := http.NewRequest(http.MethodPost, "https://openapi.growatt.com/v4/new-api/"+endpoint+"?"+q.Encode(), nil)
   if err != nil { continue }
   req.Header.Set("token", token)
   resp, err := client.Do(req)
   if err != nil { slog.Info("V4 shadow comparison", "endpoint",endpoint,"transport_error",true); continue }
   var envelope struct { Code *int `json:"code"`; Data json.RawMessage `json:"data"` }
   body, readErr := io.ReadAll(io.LimitReader(resp.Body, (1<<20)+1))
   resp.Body.Close()
   err = readErr
   if err == nil && len(body) <= 1<<20 {
    err = json.Unmarshal(body, &envelope)
    var full any
    decoder := json.NewDecoder(strings.NewReader(string(body)))
    decoder.UseNumber()
    if decoder.Decode(&full) == nil {
     slog.Info("V4 full response", "endpoint", endpoint, "http_status", resp.StatusCode, "response", redactV4Response(full, token))
    } else {
     slog.Info("V4 full response unavailable", "endpoint", endpoint, "reason", "invalid JSON")
    }
   } else {
    slog.Info("V4 full response unavailable", "endpoint", endpoint, "reason", "read error or response exceeds 1 MiB")
   }
   attrs := []any{"endpoint",endpoint,"http_status",resp.StatusCode,"api_code",envelope.Code,"duration_ms",time.Since(start).Milliseconds(),"data_null",len(envelope.Data)==0 || string(envelope.Data)=="null"}
   if err == nil && resp.StatusCode == 200 && envelope.Code != nil && *envelope.Code == 0 {
    var data any
    if json.Unmarshal(envelope.Data,&data)==nil {
     found := map[string][]float64{}
     collectV4Numbers(data,web,found)
     diagnostics := v4DiagnosticFields(endpoint,data)
     mergeV4Sensors(values, endpoint, diagnostics, time.Now())
     if data != nil { successes++ }
     if endpoint == "queryLastData" { sampleTime,_ = v4LocalTimestamp(diagnostics["timeStr"],time.Now().Location()) }
     attrs=append(attrs,"web_values",web,"v4_values",found,"diagnostics",diagnostics)
    }
   }
   slog.Info("V4 shadow comparison",attrs...)
  }
  v4ProbeMu.Lock()
  cache := v4EnergyCache[serial]
  if cache == nil { cache = &v4CachedEnergy{}; v4EnergyCache[serial] = cache }
  cache.apply(values,sampleTime,time.Now(),successes)
  v4ProbeMu.Unlock()
  if publish != nil { publish(values) }
 }()
}

func collectV4Numbers(data any, allowed map[string]float64, found map[string][]float64) {
 switch x := data.(type) {
 case map[string]any:
  for k,v := range x {
   if _,ok:=allowed[k];ok { if n,ok:=v.(float64);ok && len(found[k])<8 {found[k]=append(found[k],n)} }
   collectV4Numbers(v,allowed,found)
  }
 case []any:
  for _,v:=range x {collectV4Numbers(v,allowed,found)}
 }
}

 // Allowlisted fields only: no serial numbers, account data or arbitrary server text.
func v4DiagnosticFields(endpoint string, data any) map[string][]any {
 out := map[string][]any{}
 if endpoint=="readPower" {
  if n,ok:=data.(float64);ok {out["activePowerPercent"]=[]any{n}}
  return out
 }
 allowed:=map[string]bool{}
 for _,k:=range []string{"gridToDevicePower","deviceToGridPower","lastUpdateTime","lastUpdateTimeText","sysTime","lost","fwVersion","bmsVersion","mpptVersion","pdVersion","componentPower","smartSocketPower","defaultPower","defaultAcCouplePower","associatedInvManAndModel","eastronAmmeterControlPair","chargingSocHighLimit","chargingSocLowLimit","allowGridCharging","gridConnectionControl","eacToday","eacMonth","eacYear","eacTotal","time","timeStr","utcTime","batChargeToday","batDischargeToday","forwardTotalActiveEnergy","reverseTotalActiveEnergy"} {allowed[strings.ToLower(k)]=true}
 var walk func(any)
 walk=func(v any) {
  switch x:=v.(type) {
  case map[string]any:
   for k,val:=range x {
    if allowed[strings.ToLower(k)] && len(out[k])<8 {
     switch n:=val.(type) {
     case float64,bool: out[k]=append(out[k],n)
     case string:
      if len(n)<=40 && strings.Trim(n,"0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-.:+ TZ_")=="" {out[k]=append(out[k],n)}
     }
    }
    walk(val)
   }
  case []any: for _,val:=range x {walk(val)}
  }
 }
 walk(data)
 return out
}

func mergeV4Sensors(out map[string]any, endpoint string, fields map[string][]any, now time.Time) {
 // Growatt returns local wall-clock text alongside a misleading numeric epoch.
 // Interpret the text in the installation timezone (HA container TZ).
 if endpoint == "queryDeviceInfo" {
  if t, ok := v4LocalTimestamp(fields["lastUpdateTimeText"], now.Location()); ok { out["lastUpdateTime"] = t.UTC().Format(time.RFC3339) }
 }
 if endpoint == "queryLastData" {
  if t, ok := v4LocalTimestamp(fields["timeStr"], now.Location()); ok {
   if age := now.Sub(t).Seconds(); age >= 0 { out["dataAgeSeconds"] = int64(age) }
  }
 }
 for k, vals := range fields {
  if len(vals)!=1 {continue}
  val:=vals[0]
  switch {
  case endpoint=="queryLastData" && (k=="eacToday" || k=="eacMonth" || k=="eacYear" || k=="eacTotal"):
   if x,ok:=val.(float64);ok && x>=0 {out[k]=x}
  case endpoint=="queryDeviceInfo" && (k=="fwVersion" || k=="bmsVersion" || k=="mpptVersion" || k=="pdVersion"):
   if x,ok:=val.(string);ok && x!="" {out[k]=x}
  case endpoint=="queryDeviceInfo" && (k=="gridToDevicePower" || k=="deviceToGridPower"):
   if x,ok:=val.(float64);ok {out[k]=x}
  case endpoint=="queryDeviceInfo" && k=="lost":
   if x,ok:=val.(bool);ok {if x {out["communicationStatus"]="Disconnected"} else {out["communicationStatus"]="Connected"}}
  case endpoint=="readPower" && k=="activePowerPercent":
   if x,ok:=val.(float64);ok && x>=0 && x<=100 {out[k]=x}
  }
 }
}

func v4LocalTimestamp(values []any, loc *time.Location) (time.Time, bool) {
 if len(values) != 1 { return time.Time{}, false }
 raw, ok := values[0].(string)
 if !ok { return time.Time{}, false }
 t, err := time.ParseInLocation("2006-01-02 15:04:05", raw, loc)
 return t, err == nil && t.Year() >= 2000 && t.Year() <= 2100 && t.Format("2006-01-02 15:04:05") == raw
}

 // Preserve response structure and measurement fields; never emit credentials or identifiers.
func redactV4Response(value any, token string) any {
 switch x := value.(type) {
 case map[string]any:
  out := make(map[string]any, len(x))
  for k, v := range x {
   key := strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(k))
   sensitive := false
   for _, fragment := range []string{"token","password","passwd","secret","credential","authorization","cookie","apikey","account","username","userid","email","phone","serial","devicesn","datalogsn","associatedinvsn","batsns","shellydevicesn","deviceid","accesskey","location","alias","plantid","address","latitude","longitude","macaddress","ssid","session","owner","nickname","realname"} {
    if strings.Contains(key, fragment) { sensitive = true; break }
   }
   if sensitive || key == "sn" || key == "id" || key == "name" || key == "msg" || key == "message" {
    out[k] = "[redacted]"
   } else { out[k] = redactV4Response(v, token) }
  }
  return out
 case []any:
  out := make([]any, len(x))
  for i, v := range x { out[i] = redactV4Response(v, token) }
  return out
 case string:
  if token != "" { return strings.ReplaceAll(x, token, "[redacted]") }
 }
 return value
}

 // Cache only cumulative energy readings, never live power or control values.
 type v4CachedEnergy struct {
  values map[string]any
  sampleTime time.Time
 }
 func (c *v4CachedEnergy) apply(out map[string]any, sampleTime, now time.Time, successes int) {
  if c.values == nil { c.values = map[string]any{} }
  if !sampleTime.IsZero() && !sampleTime.After(now) && (c.sampleTime.IsZero() || !sampleTime.Before(c.sampleTime)) { c.sampleTime = sampleTime }
  for _, key := range []string{"eacToday","eacMonth","eacYear","eacTotal"} {
   if v,ok := out[key]; ok { c.values[key] = v } else if v,ok := c.values[key]; ok { out[key] = v }
  }
  if !c.sampleTime.IsZero() && !c.sampleTime.After(now) { out["dataAgeSeconds"] = int64(now.Sub(c.sampleTime).Seconds()) }
  switch successes { case 3: out["apiStatus"]="OK"; case 0: out["apiStatus"]="Error"; default: out["apiStatus"]="Partial" }
 }
