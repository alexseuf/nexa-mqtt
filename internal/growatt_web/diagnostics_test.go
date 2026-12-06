package growatt_web

import ("encoding/json"; "testing"; "time")

func TestDiagnosticMissingAndZero(t *testing.T) {
 var h GrowattNoahHistoryData
 if err := json.Unmarshal([]byte(`{"maxCellVoltage":3340,"minCellVoltage":3336,"wifiStatus":0}`), &h); err != nil { t.Fatal(err) }
 if h.MaxCellVoltage == nil || *h.MaxCellVoltage != 3340 || h.MinCellVoltage == nil || *h.MinCellVoltage != 3336 || h.WifiStatus == nil || *h.WifiStatus != 0 || h.OnGridPower != nil { t.Fatalf("unexpected diagnostics: %+v", h) }
}

func TestV4LocalDiagnosticTimestamps(t *testing.T) {
 loc, err := time.LoadLocation("Europe/Berlin")
 if err != nil { t.Fatal(err) }
 for _, tc := range []struct{ local, utc string }{
  {"2026-12-06 09:38:48", "2026-12-06T08:38:48Z"},
  {"2026-07-06 09:38:48", "2026-07-06T07:38:48Z"},
 } {
  stamp, err := time.Parse(time.RFC3339, tc.utc)
  if err != nil { t.Fatal(err) }
  now := stamp.Add(6*time.Second).In(loc)
  out := map[string]any{}
  mergeV4Sensors(out, "queryDeviceInfo", map[string][]any{"lastUpdateTimeText": {tc.local}, "lastUpdateTime": {float64(1796521128000)}}, now)
  mergeV4Sensors(out, "queryLastData", map[string][]any{"timeStr": {tc.local}}, now)
  if out["lastUpdateTime"] != tc.utc || out["dataAgeSeconds"] != int64(6) { t.Fatalf("unexpected timestamps: %v", out) }
 }
 out := map[string]any{}
 mergeV4Sensors(out, "queryLastData", map[string][]any{"time": {float64(1796521133130)}}, time.Now().In(loc))
 if _, ok := out["dataAgeSeconds"]; ok { t.Fatal("missing local timestamp must not produce an age") }
 if _, ok := v4LocalTimestamp([]any{"2026-03-29 02:30:00"}, loc); ok { t.Fatal("nonexistent DST time accepted") }
}

func TestV4CachedEnergy(t *testing.T) {
 now := time.Date(2026,12,6,11,0,0,0,time.UTC)
 c := &v4CachedEnergy{}
 first := map[string]any{"eacToday":float64(0),"eacTotal":float64(9.8),"activePowerPercent":float64(10)}
 c.apply(first,now.Add(-time.Second),now,3)
 next := map[string]any{}
 c.apply(next,time.Time{},now.Add(5*time.Minute),0)
 if next["eacToday"] != float64(0) || next["eacTotal"] != float64(9.8) || next["dataAgeSeconds"] != int64(301) || next["apiStatus"] != "Error" { t.Fatalf("unexpected cached values: %v",next) }
 if _,ok := next["activePowerPercent"]; ok { t.Fatal("live setpoint must not be cached") }
 fresh := map[string]any{"eacToday":float64(0.2)}
 c.apply(fresh,now.Add(6*time.Minute),now.Add(6*time.Minute),1)
 if fresh["eacToday"] != float64(0.2) || fresh["dataAgeSeconds"] != int64(0) || fresh["apiStatus"] != "Partial" { t.Fatalf("unexpected fresh values: %v",fresh) }
}
