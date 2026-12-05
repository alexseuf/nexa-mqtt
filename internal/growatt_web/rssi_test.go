package growatt_web
import "testing"
func TestParseLoggerRSSI(t *testing.T) {
 for _, raw := range []string{"-63","-76 dBm"} { if v,e:=parseLoggerRSSI(raw); e!=nil || v==nil { t.Fatalf("valid RSSI rejected: %s",raw) } }
 for _, raw := range []string{"0","63","","NaN","-999"} { if v,e:=parseLoggerRSSI(raw); e==nil || v!=nil { t.Fatalf("invalid RSSI accepted: %s",raw) } }
}
