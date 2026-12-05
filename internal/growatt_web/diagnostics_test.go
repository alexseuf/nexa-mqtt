package growatt_web

import ("encoding/json"; "testing")

func TestDiagnosticMissingAndZero(t *testing.T) {
 var h GrowattNoahHistoryData
 if err := json.Unmarshal([]byte(`{"maxCellVoltage":3340,"minCellVoltage":3336,"wifiStatus":0}`), &h); err != nil { t.Fatal(err) }
 if h.MaxCellVoltage == nil || *h.MaxCellVoltage != 3340 || h.MinCellVoltage == nil || *h.MinCellVoltage != 3336 || h.WifiStatus == nil || *h.WifiStatus != 0 || h.OnGridPower != nil { t.Fatalf("unexpected diagnostics: %+v", h) }
}
