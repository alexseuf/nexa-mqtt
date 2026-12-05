package growatt_web
import "testing"
func TestCollectEnergyFields(t *testing.T){
 fields:=map[string][]any{}
 collectEnergyFields(map[string]any{"obj":map[string]any{"batChargeToday":float64(0),"batteryCycles":float64(3),"batterySerialNum":"private","batteryDischargeEnergy":nil}},"",fields)
 if len(fields)!=3 || len(fields["obj.batChargeToday"])!=1 || fields["obj.batChargeToday"][0]!=float64(0) {t.Fatalf("unexpected fields: %v",fields)}
}
