package homeassistant

import (
	"fmt"
	"nexa-mqtt/pkg/models"
)

func generateSensorDiscoveryPayload(appVersion string, info DeviceInfo) []Sensor {
	device := generateDevice(info)
	origin := generateOrigin(appVersion)

	sensors := []Sensor{
		{
			CommonConfig: CommonConfig{
				Name:        "AC Power",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "ac_power"),
				DeviceClass: DeviceClassPower,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.ac_w }}",
			},
			StateClass:        StateClassMeasurement,
			UnitOfMeasurement: UnitWatt,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Solar Power",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "solar_power"),
				Icon:        IconSolarPower,
				DeviceClass: DeviceClassPower,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.solar_w }}",
			},
			StateClass:        StateClassMeasurement,
			UnitOfMeasurement: UnitWatt,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Charging Power",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "charging_power"),
				Icon:        IconBatteryPlus,
				DeviceClass: DeviceClassPower,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.charge_w }}",
			},
			StateClass:        StateClassMeasurement,
			UnitOfMeasurement: UnitWatt,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Discharge Power",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "discharge_power"),
				Icon:        IconBatteryMinus,
				DeviceClass: DeviceClassPower,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.discharge_w }}",
			},
			StateClass:        StateClassMeasurement,
			UnitOfMeasurement: UnitWatt,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Generation Total",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "generation_total"),
				DeviceClass: DeviceClassEnergy,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.generation_total_kwh }}",
			},
			StateClass:        StateClassTotalIncreasing,
			UnitOfMeasurement: UnitKilowattHours,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Generation Today",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "generation_today"),
				DeviceClass: DeviceClassEnergy,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.generation_today_kwh }}",
			},
			StateClass:        StateClassTotalIncreasing,
			UnitOfMeasurement: UnitKilowattHours,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "SoC",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "soc"),
				DeviceClass: DeviceClassBattery,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.soc }}",
			},
			StateClass:        StateClassMeasurement,
			UnitOfMeasurement: UnitPercent,
		},
		{
			CommonConfig: CommonConfig{
				Name:     "Number Of Batteries",
				UniqueId: fmt.Sprintf("%s_%s", info.SerialNumber, "battery_num"),
				Icon:     IconCarBattery,
				Device:   device,
				Origin:   origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.battery_num }}",
			},
			StateClass: StateClassMeasurement,
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Working Mode",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "work_mode"),
				DeviceClass: DeviceClassEnum,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.work_mode }}",
			},
			Options: []string{models.WorkModeLoadFirst, models.WorkModeBatteryFirst, models.SmartSelfUse},
		},
		{
			CommonConfig: CommonConfig{
				Name:        "Status",
				UniqueId:    fmt.Sprintf("%s_%s", info.SerialNumber, "status"),
				DeviceClass: DeviceClassEnum,
				Device:      device,
				Origin:      origin,
			},
			StateConfig: StateConfig{
				StateTopic:    info.StateTopic(),
				ValueTemplate: "{{ value_json.status }}",
			},
			Options: []string{
				models.Offline,
				models.WorkModeLoadFirst,
				models.WorkModeBatteryFirst,
				models.SmartSelfUse,
				models.Fault,
				models.Heating,
				models.OnGrid,
				models.OffGrid},
		},
	}

	for _, b := range info.Batteries {
		sensors = append(sensors, []Sensor{
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Timestamp", b.Alias),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, b.Alias, "time"),
					DeviceClass: DeviceClassTimestamp,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    b.StateTopic,
					ValueTemplate: "{{ value_json.time }}",
				},
			},
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s SoC", b.Alias),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, b.Alias, "soc"),
					DeviceClass: DeviceClassBattery,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    b.StateTopic,
					ValueTemplate: "{{ value_json.soc }}",
				},
				StateClass:        StateClassMeasurement,
				UnitOfMeasurement: UnitPercent,
			},
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Temperature", b.Alias),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, b.Alias, "temp"),
					DeviceClass: DeviceClassTemperature,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    b.StateTopic,
					ValueTemplate: "{{ value_json.temp }}",
				},
				StateClass:        StateClassMeasurement,
				UnitOfMeasurement: UnitCelsius,
			},
		}...)
	}

	for i, pv := range info.PVs {
		name := fmt.Sprintf("PV%d", i)
		sensors = append(sensors, []Sensor{
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Timestamp", name),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, name, "time"),
					DeviceClass: DeviceClassTimestamp,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    pv.StateTopic,
					ValueTemplate: "{{ value_json.time }}",
				},
			},
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Voltage", name),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, name, "voltage"),
					DeviceClass: DeviceClassVoltage,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    pv.StateTopic,
					ValueTemplate: "{{ value_json.voltage }}",
				},
				StateClass:        StateClassMeasurement,
				UnitOfMeasurement: UnitVoltage,
			},
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Current", name),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, name, "current"),
					DeviceClass: DeviceClassCurrent,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    pv.StateTopic,
					ValueTemplate: "{{ value_json.current }}",
				},
				StateClass:        StateClassMeasurement,
				UnitOfMeasurement: UnitCurrent,
			},
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Power", name),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, name, "power"),
					DeviceClass: DeviceClassPower,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    pv.StateTopic,
					ValueTemplate: "{{ (value_json.voltage | float * value_json.current | float) | round(2) if is_number(value_json.voltage) and is_number(value_json.current) else none }}",
				},
				StateClass:        StateClassMeasurement,
				UnitOfMeasurement: UnitWatt,
			},
			{
				CommonConfig: CommonConfig{
					Name:        fmt.Sprintf("%s Temperature", name),
					UniqueId:    fmt.Sprintf("%s_%s_%s", info.SerialNumber, name, "temp"),
					DeviceClass: DeviceClassTemperature,
					Device:      device,
					Origin:      origin,
				},
				StateConfig: StateConfig{
					StateTopic:    pv.StateTopic,
					ValueTemplate: "{{ value_json.temp }}",
				},
				StateClass:        StateClassMeasurement,
				UnitOfMeasurement: UnitCelsius,
			},
		}...)
	}

	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "CT Self Power", UniqueId: info.SerialNumber + "_smartmeter_ctSelfPower", Device: device, Origin: origin, DeviceClass: DeviceClassPower}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.ctSelfPower if value_json.ctFlag | default(none) == 1 and value_json.ctSelfPower is defined else none }}" }, StateClass: StateClassMeasurement, UnitOfMeasurement: UnitWatt})
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "Total Household Load", UniqueId: info.SerialNumber + "_smartmeter_totalHouseholdLoad", Device: device, Origin: origin, DeviceClass: DeviceClassPower}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.totalHouseholdLoad if value_json.ctFlag | default(none) == 1 and value_json.ctSelfPower is defined and value_json.ctSelfPower is not none and value_json.totalHouseholdLoad is defined else none }}" }, StateClass: StateClassMeasurement, UnitOfMeasurement: UnitWatt})
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "CT Flag", UniqueId: info.SerialNumber + "_smartmeter_ctFlag", Device: device, Origin: origin}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.ctFlag }}" }})
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "Total Active Power", UniqueId: info.SerialNumber + "_smartmeter_totalActivePower", Device: device, Origin: origin, DeviceClass: DeviceClassPower}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.totalActivePower }}" }, StateClass: StateClassMeasurement, UnitOfMeasurement: UnitWatt})
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "Phase A Active Power", UniqueId: info.SerialNumber + "_smartmeter_phaseAActivePower", Device: device, Origin: origin, DeviceClass: DeviceClassPower}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.phaseAActivePower }}" }, StateClass: StateClassMeasurement, UnitOfMeasurement: UnitWatt})
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "Phase B Active Power", UniqueId: info.SerialNumber + "_smartmeter_phaseBActivePower", Device: device, Origin: origin, DeviceClass: DeviceClassPower}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.phaseBActivePower }}" }, StateClass: StateClassMeasurement, UnitOfMeasurement: UnitWatt})
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "Phase C Active Power", UniqueId: info.SerialNumber + "_smartmeter_phaseCActivePower", Device: device, Origin: origin, DeviceClass: DeviceClassPower}, StateConfig: StateConfig{StateTopic: info.StateTopic() + "/smartmeter", ValueTemplate: "{{ value_json.phaseCActivePower }}" }, StateClass: StateClassMeasurement, UnitOfMeasurement: UnitWatt})

	for _, field := range []struct{ key, name, unit string }{
		{"maxCellVoltage", "Maximum Cell Voltage", "mV"},
		{"minCellVoltage", "Minimum Cell Voltage", "mV"},
		{"batteryCycles", "Battery Cycles", ""},
 {"batteryChargingStatus", "Battery Charging Status", ""},
 {"batteryVoltage", "Battery Voltage", "V"},
 {"batteryCurrent", "Battery Current", "A"},
		{"batterySoh", "Battery SOH", "%"},
		{"systemTemp", "System Temperature", "°C"},
		{"onGridVoltage", "On Grid Voltage", "V"},
		{"onGridCurrent", "On Grid Current", "A"},
		{"onGridPower", "On Grid Power", "W"},
		{"offGridVoltage", "Off Grid Voltage", "V"},
		{"offGridCurrent", "Off Grid Current", "A"},
		{"offGridPower", "Off Grid Power", "W"},
		{"wifiStatus", "WiFi Status", ""},
		{"wifiRssi", "WiFi RSSI", "dBm"},
		{"reverseTotalActiveEnergy", "Reverse Active Energy Raw", ""},
		{"forwardTotalActiveEnergy", "Forward Active Energy Raw", ""},
		{"batDischargeToday", "Battery Discharge Today Raw", ""},
		{"batChargeToday", "Battery Charge Today Raw", ""},
		{"pdFaultStatus", "Power Electronics Fault Status", ""},
		{"faultStatus", "Fault Status", ""},
		{"pdWarnStatus", "Power Electronics Warning Status", ""},
		{"mpptProtectStatus", "MPPT Protection Status", ""},
		{"battery1WarnStatus", "Battery 1 Warning Status", ""},
		{"battery1ProtectStatus", "Battery 1 Protection Status", ""},
		{"acCoupleWarnStatus", "AC Couple Warning Status", ""},
		{"acCoupleProtectStatus", "AC Couple Protection Status", ""},
	} {
		sensor := Sensor{CommonConfig: CommonConfig{Name: field.name, UniqueId: info.SerialNumber + "_diagnostic_" + field.key, Device: device, Origin: origin}, StateConfig: StateConfig{StateTopic: info.StateTopic()+"/smartmeter", ValueTemplate: fmt.Sprintf("{{ value_json.%s if value_json.%s is defined and value_json.%s is not none else none }}", field.key, field.key, field.key)}, UnitOfMeasurement: Unit(field.unit)}
		if field.unit != "" { sensor.StateClass = StateClassMeasurement }
 if field.key == "batteryChargingStatus" { sensor.DeviceClass = DeviceClassEnum; sensor.Options = []string{"Standby","Laden","Entladen","Unbekannt"}; sensor.ValueTemplate = "{{ {0: 'Standby', 1: 'Laden', 2: 'Entladen'}.get(value_json.batteryChargingStatus, 'Unbekannt') if value_json.batteryChargingStatus is defined and value_json.batteryChargingStatus is not none else none }}" }
		sensors = append(sensors, sensor)
	}
	sensors = append(sensors, Sensor{CommonConfig: CommonConfig{Name: "Cell Voltage Difference", UniqueId: info.SerialNumber+"_diagnostic_cellDelta", Device: device, Origin: origin}, StateConfig: StateConfig{StateTopic: info.StateTopic()+"/smartmeter", ValueTemplate: "{{ (value_json.maxCellVoltage - value_json.minCellVoltage) if is_number(value_json.maxCellVoltage) and is_number(value_json.minCellVoltage) and value_json.minCellVoltage > 0 and value_json.maxCellVoltage >= value_json.minCellVoltage else none }}"}, UnitOfMeasurement: "mV", StateClass: StateClassMeasurement})

	for i := 0; i < 9; i++ {
		for _, field := range []struct{ key, name string }{
			{"enable", "Enabled"}, {"mode", "Mode"}, {"start", "Start"}, {"end", "End"},
			{"power", "Output Power"}, {"chargePower", "Charge Power"}, {"repeat", "Repeat"},
		} {
			sensor := Sensor{
				CommonConfig: CommonConfig{Name: fmt.Sprintf("Schedule %d %s", i+1, field.name), UniqueId: fmt.Sprintf("%s_schedule_%d_%s", info.SerialNumber, i+1, field.key), Device: device, Origin: origin},
				StateConfig: StateConfig{StateTopic: info.StateTopic()+"/schedules", ValueTemplate: fmt.Sprintf("{{ value_json[%d].%s }}", i, field.key)},
			}
			if field.key == "power" || field.key == "chargePower" {
				sensor.DeviceClass = DeviceClassPower
				sensor.UnitOfMeasurement = UnitWatt
			}
			sensors = append(sensors, sensor)
		}
	}

 for _,field:=range []struct{key,name,unit string}{
 {"eacToday","V4 AC Energy Today","kWh"},
 {"eacMonth","V4 AC Energy Month","kWh"},
 {"eacYear","V4 AC Energy Year","kWh"},
 {"eacTotal","V4 AC Energy Total","kWh"},
 {"fwVersion","V4 Main Firmware",""},
 {"bmsVersion","V4 BMS Firmware",""},
 {"mpptVersion","V4 MPPT Firmware",""},
 {"pdVersion","V4 Power Electronics Firmware",""},
 {"lastUpdateTime","V4 Last Device Update",""},
 {"dataAgeSeconds","V4 Data Age At Poll","s"},
 {"communicationStatus","V4 Communication Status",""},
 {"apiStatus","V4 API Status",""},
 {"gridToDevicePower","V4 Grid To Device Raw","W"},
 {"deviceToGridPower","V4 Device To Grid Raw","W"},
 {"activePowerPercent","V4 Active Power Setpoint","%"},
 } {
 sensor:=Sensor{CommonConfig:CommonConfig{Name:field.name,UniqueId:info.SerialNumber+"_v4_"+field.key,Device:device,Origin:origin},StateConfig:StateConfig{StateTopic:info.StateTopic()+"/v4diagnostics",ValueTemplate:fmt.Sprintf("{{ value_json.%s | default(none) }}",field.key)},UnitOfMeasurement:Unit(field.unit)}
 if field.key=="lastUpdateTime" {sensor.DeviceClass="timestamp"}
 if field.unit=="kWh" {sensor.DeviceClass=DeviceClassEnergy; sensor.StateClass=StateClassTotalIncreasing}
 sensors=append(sensors,sensor)
 }
 return sensors
}
