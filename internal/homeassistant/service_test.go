package homeassistant

import (
	"encoding/json"
	"strings"
	"testing"
)

func Test_sendDiscovery(t *testing.T) {

	mockClient := MockMqttClient{}
	service := &Service{
		options: Options{
			MqttClient:  &mockClient,
			TopicPrefix: "homeassistant",
			Version:     "version",
		},
		devices: []DeviceInfo{
			{
				SerialNumber: "device123",
				TopicPrefix:  "test",
				Batteries: []BatteryInfo{
					{
						Alias:      "BAT0",
						StateTopic: "test/device123/BAT0",
					},
					{
						Alias:      "BAT1",
						StateTopic: "test/device123/BAT1",
					},
				},
				PVs: []PVInfo{
					{
						StateTopic: "test/device123/PV0",
					},
					{
						StateTopic: "test/device123/PV1",
					},
					{
						StateTopic: "test/device123/PV2",
					},
					{
						StateTopic: "test/device123/PV3",
					},
				},
			},
			{
				SerialNumber: "device234",
				TopicPrefix:  "test",
				Batteries: []BatteryInfo{
					{
						Alias:      "BAT0",
						StateTopic: "test/device234/BAT0",
					},
				},
				PVs: []PVInfo{
					{
						StateTopic: "test/device234/PV0",
					},
					{
						StateTopic: "test/device234/PV1",
					},
					{
						StateTopic: "test/device234/PV2",
					},
					{
						StateTopic: "test/device234/PV3",
					},
				},
			},
		},
	}

	setupTopics(&mockClient, "device123")
	setupSwitchTopics(&mockClient, "device123")
	setupBatteryTopics(&mockClient, "device123", "BAT0")
	setupBatteryTopics(&mockClient, "device123", "BAT1")
	setupPVTopics(&mockClient, "device123", "PV0")
	setupPVTopics(&mockClient, "device123", "PV1")
	setupPVTopics(&mockClient, "device123", "PV2")
	setupPVTopics(&mockClient, "device123", "PV3")
	setupTopics(&mockClient, "device234")
	setupSwitchTopics(&mockClient, "device234")
	setupBatteryTopics(&mockClient, "device234", "BAT0")
	setupPVTopics(&mockClient, "device234", "PV0")
	setupPVTopics(&mockClient, "device234", "PV1")
	setupPVTopics(&mockClient, "device234", "PV2")
	setupPVTopics(&mockClient, "device234", "PV3")

	service.sendDiscovery()

	mockClient.AssertExpectations(t)
}

func Test_sendDiscoverySwitchAsSelect(t *testing.T) {

	mockClient := MockMqttClient{}
	service := &Service{
		options: Options{
			MqttClient:     &mockClient,
			TopicPrefix:    "homeassistant",
			Version:        "version",
			SwitchAsSelect: true,
		},
		devices: []DeviceInfo{
			{
				SerialNumber: "device123",
				TopicPrefix:  "test",
				Batteries: []BatteryInfo{
					{
						Alias:      "BAT0",
						StateTopic: "test/device123/BAT0",
					},
					{
						Alias:      "BAT1",
						StateTopic: "test/device123/BAT1",
					},
				},
				PVs: []PVInfo{
					{
						StateTopic: "test/device123/PV0",
					},
					{
						StateTopic: "test/device123/PV1",
					},
					{
						StateTopic: "test/device123/PV2",
					},
					{
						StateTopic: "test/device123/PV3",
					},
				},
			},
			{
				SerialNumber: "device234",
				TopicPrefix:  "test",
				Batteries: []BatteryInfo{
					{
						Alias:      "BAT0",
						StateTopic: "test/device234/BAT0",
					},
				},
				PVs: []PVInfo{
					{
						StateTopic: "test/device234/PV0",
					},
					{
						StateTopic: "test/device234/PV1",
					},
					{
						StateTopic: "test/device234/PV2",
					},
					{
						StateTopic: "test/device234/PV3",
					},
				},
			},
		},
	}

	setupTopics(&mockClient, "device123")
	setupSwitchTopicsAsSelect(&mockClient, "device123")
	setupBatteryTopics(&mockClient, "device123", "BAT0")
	setupBatteryTopics(&mockClient, "device123", "BAT1")
	setupPVTopics(&mockClient, "device123", "PV0")
	setupPVTopics(&mockClient, "device123", "PV1")
	setupPVTopics(&mockClient, "device123", "PV2")
	setupPVTopics(&mockClient, "device123", "PV3")
	setupTopics(&mockClient, "device234")
	setupSwitchTopicsAsSelect(&mockClient, "device234")
	setupBatteryTopics(&mockClient, "device234", "BAT0")
	setupPVTopics(&mockClient, "device234", "PV0")
	setupPVTopics(&mockClient, "device234", "PV1")
	setupPVTopics(&mockClient, "device234", "PV2")
	setupPVTopics(&mockClient, "device234", "PV3")

	service.sendDiscovery()

	mockClient.AssertExpectations(t)
}

func setupTopics(mockClient *MockMqttClient, serial string) {
	r := strings.NewReplacer("$SERIAL", serial)
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4ACEnergyToday/config"), r.Replace(`{"name":"V4 AC Energy Today","unique_id":"$SERIAL_v4_eacToday","device_class":"energy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.eacToday | default(none) }}","state_class":"total_increasing","unit_of_measurement":"kWh"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4ACEnergyMonth/config"), r.Replace(`{"name":"V4 AC Energy Month","unique_id":"$SERIAL_v4_eacMonth","device_class":"energy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.eacMonth | default(none) }}","state_class":"total_increasing","unit_of_measurement":"kWh"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4ACEnergyYear/config"), r.Replace(`{"name":"V4 AC Energy Year","unique_id":"$SERIAL_v4_eacYear","device_class":"energy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.eacYear | default(none) }}","state_class":"total_increasing","unit_of_measurement":"kWh"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4ACEnergyTotal/config"), r.Replace(`{"name":"V4 AC Energy Total","unique_id":"$SERIAL_v4_eacTotal","device_class":"energy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.eacTotal | default(none) }}","state_class":"total_increasing","unit_of_measurement":"kWh"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4MainFirmware/config"), r.Replace(`{"name":"V4 Main Firmware","unique_id":"$SERIAL_v4_fwVersion","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.fwVersion | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4BMSFirmware/config"), r.Replace(`{"name":"V4 BMS Firmware","unique_id":"$SERIAL_v4_bmsVersion","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.bmsVersion | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4MPPTFirmware/config"), r.Replace(`{"name":"V4 MPPT Firmware","unique_id":"$SERIAL_v4_mpptVersion","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.mpptVersion | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4PowerElectronicsFirmware/config"), r.Replace(`{"name":"V4 Power Electronics Firmware","unique_id":"$SERIAL_v4_pdVersion","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.pdVersion | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4LastDeviceUpdate/config"), r.Replace(`{"name":"V4 Last Device Update","unique_id":"$SERIAL_v4_lastUpdateTime","device_class":"timestamp","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.lastUpdateTime | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4DataAgeAtPoll/config"), r.Replace(`{"name":"V4 Data Age At Poll","unique_id":"$SERIAL_v4_dataAgeSeconds","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.dataAgeSeconds | default(none) }}","unit_of_measurement":"s"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4CommunicationStatus/config"), r.Replace(`{"name":"V4 Communication Status","unique_id":"$SERIAL_v4_communicationStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.communicationStatus | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4APIStatus/config"), r.Replace(`{"name":"V4 API Status","unique_id":"$SERIAL_v4_apiStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.apiStatus | default(none) }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4GridToDeviceRaw/config"), r.Replace(`{"name":"V4 Grid To Device Raw","unique_id":"$SERIAL_v4_gridToDevicePower","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.gridToDevicePower | default(none) }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4DeviceToGridRaw/config"), r.Replace(`{"name":"V4 Device To Grid Raw","unique_id":"$SERIAL_v4_deviceToGridPower","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.deviceToGridPower | default(none) }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/V4ActivePowerSetpoint/config"), r.Replace(`{"name":"V4 Active Power Setpoint","unique_id":"$SERIAL_v4_activePowerPercent","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/v4diagnostics","value_template":"{{ value_json.activePowerPercent | default(none) }}","unit_of_measurement":"%"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/MaximumCellVoltage/config"), r.Replace(`{"name":"Maximum Cell Voltage","unique_id":"$SERIAL_diagnostic_maxCellVoltage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.maxCellVoltage if value_json.maxCellVoltage is defined and value_json.maxCellVoltage is not none else none }}","state_class":"measurement","unit_of_measurement":"mV"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/MinimumCellVoltage/config"), r.Replace(`{"name":"Minimum Cell Voltage","unique_id":"$SERIAL_diagnostic_minCellVoltage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.minCellVoltage if value_json.minCellVoltage is defined and value_json.minCellVoltage is not none else none }}","state_class":"measurement","unit_of_measurement":"mV"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatteryCycles/config"), r.Replace(`{"name":"Battery Cycles","unique_id":"$SERIAL_diagnostic_batteryCycles","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.batteryCycles if value_json.batteryCycles is defined and value_json.batteryCycles is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatteryChargingStatus/config"), r.Replace(`{"name":"Battery Charging Status","unique_id":"$SERIAL_diagnostic_batteryChargingStatus","device_class":"enum","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ {0: 'Standby', 1: 'Laden', 2: 'Entladen'}.get(value_json.batteryChargingStatus, 'Unbekannt') if value_json.batteryChargingStatus is defined and value_json.batteryChargingStatus is not none else none }}","options":["Standby","Laden","Entladen","Unbekannt"]}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatteryVoltage/config"), r.Replace(`{"name":"Battery Voltage","unique_id":"$SERIAL_diagnostic_batteryVoltage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.batteryVoltage if value_json.batteryVoltage is defined and value_json.batteryVoltage is not none else none }}","state_class":"measurement","unit_of_measurement":"V"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatteryCurrent/config"), r.Replace(`{"name":"Battery Current","unique_id":"$SERIAL_diagnostic_batteryCurrent","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.batteryCurrent if value_json.batteryCurrent is defined and value_json.batteryCurrent is not none else none }}","state_class":"measurement","unit_of_measurement":"A"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatterySOH/config"), r.Replace(`{"name":"Battery SOH","unique_id":"$SERIAL_diagnostic_batterySoh","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.batterySoh if value_json.batterySoh is defined and value_json.batterySoh is not none else none }}","state_class":"measurement","unit_of_measurement":"%"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/SystemTemperature/config"), r.Replace(`{"name":"System Temperature","unique_id":"$SERIAL_diagnostic_systemTemp","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.systemTemp if value_json.systemTemp is defined and value_json.systemTemp is not none else none }}","state_class":"measurement","unit_of_measurement":"°C"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/OnGridVoltage/config"), r.Replace(`{"name":"On Grid Voltage","unique_id":"$SERIAL_diagnostic_onGridVoltage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.onGridVoltage if value_json.onGridVoltage is defined and value_json.onGridVoltage is not none else none }}","state_class":"measurement","unit_of_measurement":"V"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/OnGridCurrent/config"), r.Replace(`{"name":"On Grid Current","unique_id":"$SERIAL_diagnostic_onGridCurrent","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.onGridCurrent if value_json.onGridCurrent is defined and value_json.onGridCurrent is not none else none }}","state_class":"measurement","unit_of_measurement":"A"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/OnGridPower/config"), r.Replace(`{"name":"On Grid Power","unique_id":"$SERIAL_diagnostic_onGridPower","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.onGridPower if value_json.onGridPower is defined and value_json.onGridPower is not none else none }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/OffGridVoltage/config"), r.Replace(`{"name":"Off Grid Voltage","unique_id":"$SERIAL_diagnostic_offGridVoltage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.offGridVoltage if value_json.offGridVoltage is defined and value_json.offGridVoltage is not none else none }}","state_class":"measurement","unit_of_measurement":"V"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/OffGridCurrent/config"), r.Replace(`{"name":"Off Grid Current","unique_id":"$SERIAL_diagnostic_offGridCurrent","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.offGridCurrent if value_json.offGridCurrent is defined and value_json.offGridCurrent is not none else none }}","state_class":"measurement","unit_of_measurement":"A"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/OffGridPower/config"), r.Replace(`{"name":"Off Grid Power","unique_id":"$SERIAL_diagnostic_offGridPower","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.offGridPower if value_json.offGridPower is defined and value_json.offGridPower is not none else none }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/WiFiStatus/config"), r.Replace(`{"name":"WiFi Status","unique_id":"$SERIAL_diagnostic_wifiStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.wifiStatus if value_json.wifiStatus is defined and value_json.wifiStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/ReverseActiveEnergyRaw/config"), r.Replace(`{"name":"Reverse Active Energy Raw","unique_id":"$SERIAL_diagnostic_reverseTotalActiveEnergy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.reverseTotalActiveEnergy if value_json.reverseTotalActiveEnergy is defined and value_json.reverseTotalActiveEnergy is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/ForwardActiveEnergyRaw/config"), r.Replace(`{"name":"Forward Active Energy Raw","unique_id":"$SERIAL_diagnostic_forwardTotalActiveEnergy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.forwardTotalActiveEnergy if value_json.forwardTotalActiveEnergy is defined and value_json.forwardTotalActiveEnergy is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatteryDischargeTodayRaw/config"), r.Replace(`{"name":"Battery Discharge Today Raw","unique_id":"$SERIAL_diagnostic_batDischargeToday","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.batDischargeToday if value_json.batDischargeToday is defined and value_json.batDischargeToday is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/BatteryChargeTodayRaw/config"), r.Replace(`{"name":"Battery Charge Today Raw","unique_id":"$SERIAL_diagnostic_batChargeToday","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.batChargeToday if value_json.batChargeToday is defined and value_json.batChargeToday is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/WiFiRSSI/config"), r.Replace(`{"name":"WiFi RSSI","unique_id":"$SERIAL_diagnostic_wifiRssi","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.wifiRssi if value_json.wifiRssi is defined and value_json.wifiRssi is not none else none }}","state_class":"measurement","unit_of_measurement":"dBm"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/PowerElectronicsFaultStatus/config"), r.Replace(`{"name":"Power Electronics Fault Status","unique_id":"$SERIAL_diagnostic_pdFaultStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.pdFaultStatus if value_json.pdFaultStatus is defined and value_json.pdFaultStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/FaultStatus/config"), r.Replace(`{"name":"Fault Status","unique_id":"$SERIAL_diagnostic_faultStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.faultStatus if value_json.faultStatus is defined and value_json.faultStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/PowerElectronicsWarningStatus/config"), r.Replace(`{"name":"Power Electronics Warning Status","unique_id":"$SERIAL_diagnostic_pdWarnStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.pdWarnStatus if value_json.pdWarnStatus is defined and value_json.pdWarnStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/MPPTProtectionStatus/config"), r.Replace(`{"name":"MPPT Protection Status","unique_id":"$SERIAL_diagnostic_mpptProtectStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.mpptProtectStatus if value_json.mpptProtectStatus is defined and value_json.mpptProtectStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Battery1WarningStatus/config"), r.Replace(`{"name":"Battery 1 Warning Status","unique_id":"$SERIAL_diagnostic_battery1WarnStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.battery1WarnStatus if value_json.battery1WarnStatus is defined and value_json.battery1WarnStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Battery1ProtectionStatus/config"), r.Replace(`{"name":"Battery 1 Protection Status","unique_id":"$SERIAL_diagnostic_battery1ProtectStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.battery1ProtectStatus if value_json.battery1ProtectStatus is defined and value_json.battery1ProtectStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/ACCoupleWarningStatus/config"), r.Replace(`{"name":"AC Couple Warning Status","unique_id":"$SERIAL_diagnostic_acCoupleWarnStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.acCoupleWarnStatus if value_json.acCoupleWarnStatus is defined and value_json.acCoupleWarnStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/ACCoupleProtectionStatus/config"), r.Replace(`{"name":"AC Couple Protection Status","unique_id":"$SERIAL_diagnostic_acCoupleProtectStatus","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.acCoupleProtectStatus if value_json.acCoupleProtectStatus is defined and value_json.acCoupleProtectStatus is not none else none }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/CellVoltageDifference/config"), r.Replace(`{"name":"Cell Voltage Difference","unique_id":"$SERIAL_diagnostic_cellDelta","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ (value_json.maxCellVoltage - value_json.minCellVoltage) if is_number(value_json.maxCellVoltage) and is_number(value_json.minCellVoltage) and value_json.minCellVoltage \u003e 0 and value_json.maxCellVoltage \u003e= value_json.minCellVoltage else none }}","state_class":"measurement","unit_of_measurement":"mV"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/CTSelfPower/config"), r.Replace(`{"name":"CT Self Power","unique_id":"$SERIAL_smartmeter_ctSelfPower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.ctSelfPower if value_json.ctFlag | default(none) == 1 and value_json.ctSelfPower is defined else none }}","state_class":"measurement","unit_of_measurement":"W","availability":[{"topic":"test/availability"},{"topic":"test/$SERIAL/smartmeter","value_template":"{{ 'online' if value_json.ctFlag is defined and value_json.ctFlag is not boolean and value_json.ctFlag == 1 and value_json.ctSelfPower is defined and value_json.ctSelfPower is not boolean and is_number(value_json.ctSelfPower) else 'offline' }}"}],"availability_mode":"all"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/TotalHouseholdLoad/config"), r.Replace(`{"name":"Total Household Load","unique_id":"$SERIAL_smartmeter_totalHouseholdLoad","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.totalHouseholdLoad if value_json.ctFlag | default(none) == 1 and value_json.ctSelfPower is defined and value_json.ctSelfPower is not none and value_json.totalHouseholdLoad is defined else none }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/CTFlag/config"), r.Replace(`{"name":"CT Flag","unique_id":"$SERIAL_smartmeter_ctFlag","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.ctFlag }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1Enabled/config"), r.Replace(`{"name":"Schedule 1 Enabled","unique_id":"$SERIAL_schedule_1_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1Mode/config"), r.Replace(`{"name":"Schedule 1 Mode","unique_id":"$SERIAL_schedule_1_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1Start/config"), r.Replace(`{"name":"Schedule 1 Start","unique_id":"$SERIAL_schedule_1_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1End/config"), r.Replace(`{"name":"Schedule 1 End","unique_id":"$SERIAL_schedule_1_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1OutputPower/config"), r.Replace(`{"name":"Schedule 1 Output Power","unique_id":"$SERIAL_schedule_1_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1ChargePower/config"), r.Replace(`{"name":"Schedule 1 Charge Power","unique_id":"$SERIAL_schedule_1_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule1Repeat/config"), r.Replace(`{"name":"Schedule 1 Repeat","unique_id":"$SERIAL_schedule_1_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[0].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2Enabled/config"), r.Replace(`{"name":"Schedule 2 Enabled","unique_id":"$SERIAL_schedule_2_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2Mode/config"), r.Replace(`{"name":"Schedule 2 Mode","unique_id":"$SERIAL_schedule_2_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2Start/config"), r.Replace(`{"name":"Schedule 2 Start","unique_id":"$SERIAL_schedule_2_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2End/config"), r.Replace(`{"name":"Schedule 2 End","unique_id":"$SERIAL_schedule_2_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2OutputPower/config"), r.Replace(`{"name":"Schedule 2 Output Power","unique_id":"$SERIAL_schedule_2_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2ChargePower/config"), r.Replace(`{"name":"Schedule 2 Charge Power","unique_id":"$SERIAL_schedule_2_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule2Repeat/config"), r.Replace(`{"name":"Schedule 2 Repeat","unique_id":"$SERIAL_schedule_2_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[1].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3Enabled/config"), r.Replace(`{"name":"Schedule 3 Enabled","unique_id":"$SERIAL_schedule_3_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3Mode/config"), r.Replace(`{"name":"Schedule 3 Mode","unique_id":"$SERIAL_schedule_3_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3Start/config"), r.Replace(`{"name":"Schedule 3 Start","unique_id":"$SERIAL_schedule_3_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3End/config"), r.Replace(`{"name":"Schedule 3 End","unique_id":"$SERIAL_schedule_3_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3OutputPower/config"), r.Replace(`{"name":"Schedule 3 Output Power","unique_id":"$SERIAL_schedule_3_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3ChargePower/config"), r.Replace(`{"name":"Schedule 3 Charge Power","unique_id":"$SERIAL_schedule_3_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule3Repeat/config"), r.Replace(`{"name":"Schedule 3 Repeat","unique_id":"$SERIAL_schedule_3_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[2].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4Enabled/config"), r.Replace(`{"name":"Schedule 4 Enabled","unique_id":"$SERIAL_schedule_4_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4Mode/config"), r.Replace(`{"name":"Schedule 4 Mode","unique_id":"$SERIAL_schedule_4_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4Start/config"), r.Replace(`{"name":"Schedule 4 Start","unique_id":"$SERIAL_schedule_4_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4End/config"), r.Replace(`{"name":"Schedule 4 End","unique_id":"$SERIAL_schedule_4_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4OutputPower/config"), r.Replace(`{"name":"Schedule 4 Output Power","unique_id":"$SERIAL_schedule_4_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4ChargePower/config"), r.Replace(`{"name":"Schedule 4 Charge Power","unique_id":"$SERIAL_schedule_4_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule4Repeat/config"), r.Replace(`{"name":"Schedule 4 Repeat","unique_id":"$SERIAL_schedule_4_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[3].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5Enabled/config"), r.Replace(`{"name":"Schedule 5 Enabled","unique_id":"$SERIAL_schedule_5_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5Mode/config"), r.Replace(`{"name":"Schedule 5 Mode","unique_id":"$SERIAL_schedule_5_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5Start/config"), r.Replace(`{"name":"Schedule 5 Start","unique_id":"$SERIAL_schedule_5_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5End/config"), r.Replace(`{"name":"Schedule 5 End","unique_id":"$SERIAL_schedule_5_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5OutputPower/config"), r.Replace(`{"name":"Schedule 5 Output Power","unique_id":"$SERIAL_schedule_5_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5ChargePower/config"), r.Replace(`{"name":"Schedule 5 Charge Power","unique_id":"$SERIAL_schedule_5_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule5Repeat/config"), r.Replace(`{"name":"Schedule 5 Repeat","unique_id":"$SERIAL_schedule_5_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[4].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6Enabled/config"), r.Replace(`{"name":"Schedule 6 Enabled","unique_id":"$SERIAL_schedule_6_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6Mode/config"), r.Replace(`{"name":"Schedule 6 Mode","unique_id":"$SERIAL_schedule_6_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6Start/config"), r.Replace(`{"name":"Schedule 6 Start","unique_id":"$SERIAL_schedule_6_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6End/config"), r.Replace(`{"name":"Schedule 6 End","unique_id":"$SERIAL_schedule_6_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6OutputPower/config"), r.Replace(`{"name":"Schedule 6 Output Power","unique_id":"$SERIAL_schedule_6_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6ChargePower/config"), r.Replace(`{"name":"Schedule 6 Charge Power","unique_id":"$SERIAL_schedule_6_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule6Repeat/config"), r.Replace(`{"name":"Schedule 6 Repeat","unique_id":"$SERIAL_schedule_6_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[5].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7Enabled/config"), r.Replace(`{"name":"Schedule 7 Enabled","unique_id":"$SERIAL_schedule_7_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7Mode/config"), r.Replace(`{"name":"Schedule 7 Mode","unique_id":"$SERIAL_schedule_7_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7Start/config"), r.Replace(`{"name":"Schedule 7 Start","unique_id":"$SERIAL_schedule_7_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7End/config"), r.Replace(`{"name":"Schedule 7 End","unique_id":"$SERIAL_schedule_7_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7OutputPower/config"), r.Replace(`{"name":"Schedule 7 Output Power","unique_id":"$SERIAL_schedule_7_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7ChargePower/config"), r.Replace(`{"name":"Schedule 7 Charge Power","unique_id":"$SERIAL_schedule_7_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule7Repeat/config"), r.Replace(`{"name":"Schedule 7 Repeat","unique_id":"$SERIAL_schedule_7_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[6].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8Enabled/config"), r.Replace(`{"name":"Schedule 8 Enabled","unique_id":"$SERIAL_schedule_8_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8Mode/config"), r.Replace(`{"name":"Schedule 8 Mode","unique_id":"$SERIAL_schedule_8_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8Start/config"), r.Replace(`{"name":"Schedule 8 Start","unique_id":"$SERIAL_schedule_8_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8End/config"), r.Replace(`{"name":"Schedule 8 End","unique_id":"$SERIAL_schedule_8_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8OutputPower/config"), r.Replace(`{"name":"Schedule 8 Output Power","unique_id":"$SERIAL_schedule_8_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8ChargePower/config"), r.Replace(`{"name":"Schedule 8 Charge Power","unique_id":"$SERIAL_schedule_8_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule8Repeat/config"), r.Replace(`{"name":"Schedule 8 Repeat","unique_id":"$SERIAL_schedule_8_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[7].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9Enabled/config"), r.Replace(`{"name":"Schedule 9 Enabled","unique_id":"$SERIAL_schedule_9_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].enable }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9Mode/config"), r.Replace(`{"name":"Schedule 9 Mode","unique_id":"$SERIAL_schedule_9_mode","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].mode }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9Start/config"), r.Replace(`{"name":"Schedule 9 Start","unique_id":"$SERIAL_schedule_9_start","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].start }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9End/config"), r.Replace(`{"name":"Schedule 9 End","unique_id":"$SERIAL_schedule_9_end","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].end }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9OutputPower/config"), r.Replace(`{"name":"Schedule 9 Output Power","unique_id":"$SERIAL_schedule_9_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].power }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9ChargePower/config"), r.Replace(`{"name":"Schedule 9 Charge Power","unique_id":"$SERIAL_schedule_9_chargePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].chargePower }}","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/Schedule9Repeat/config"), r.Replace(`{"name":"Schedule 9 Repeat","unique_id":"$SERIAL_schedule_9_repeat","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/schedules","value_template":"{{ value_json[8].repeat }}"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/TotalActivePower/config"), r.Replace(`{"name":"Total Active Power","unique_id":"$SERIAL_smartmeter_totalActivePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.totalActivePower }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/PhaseAActivePower/config"), r.Replace(`{"name":"Phase A Active Power","unique_id":"$SERIAL_smartmeter_phaseAActivePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.phaseAActivePower }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/PhaseBActivePower/config"), r.Replace(`{"name":"Phase B Active Power","unique_id":"$SERIAL_smartmeter_phaseBActivePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.phaseBActivePower }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(r.Replace("homeassistant/sensor/nexa_$SERIAL/PhaseCActivePower/config"), r.Replace(`{"name":"Phase C Active Power","unique_id":"$SERIAL_smartmeter_phaseCActivePower","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/smartmeter","value_template":"{{ value_json.phaseCActivePower }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/ACPower/config"),
		r.Replace(`{"name":"AC Power","unique_id":"$SERIAL_ac_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.ac_w }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/SolarPower/config"),
		r.Replace(`{"name":"Solar Power","unique_id":"$SERIAL_solar_power","icon":"mdi:solar-power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.solar_w }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/SoC/config"),
		r.Replace(`{"name":"SoC","unique_id":"$SERIAL_soc","device_class":"battery","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.soc }}","state_class":"measurement","unit_of_measurement":"%"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/ChargingPower/config"),
		r.Replace(`{"name":"Charging Power","unique_id":"$SERIAL_charging_power","icon":"mdi:battery-plus","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.charge_w }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/DischargePower/config"),
		r.Replace(`{"name":"Discharge Power","unique_id":"$SERIAL_discharge_power","icon":"mdi:battery-minus","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.discharge_w }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/NumberOfBatteries/config"),
		r.Replace(`{"name":"Number Of Batteries","unique_id":"$SERIAL_battery_num","icon":"mdi:car-battery","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.battery_num }}","state_class":"measurement"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/GenerationTotal/config"),
		r.Replace(`{"name":"Generation Total","unique_id":"$SERIAL_generation_total","device_class":"energy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.generation_total_kwh }}","state_class":"total_increasing","unit_of_measurement":"kWh"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/GenerationToday/config"),
		r.Replace(`{"name":"Generation Today","unique_id":"$SERIAL_generation_today","device_class":"energy","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.generation_today_kwh }}","state_class":"total_increasing","unit_of_measurement":"kWh"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/WorkingMode/config"),
		r.Replace(`{"name":"Working Mode","unique_id":"$SERIAL_work_mode","device_class":"enum","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.work_mode }}","options":["load_first","battery_first","smart_self_use"]}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/Status/config"),
		r.Replace(`{"name":"Status","unique_id":"$SERIAL_status","device_class":"enum","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ value_json.status }}","options":["offline","load_first","battery_first","smart_self_use","fault","heating","on_grid","off_grid"]}`))

	mockClient.OnPublish(
		r.Replace("homeassistant/number/nexa_$SERIAL/ChargingLimit/config"),
		r.Replace(`{"name":"Charging Limit","unique_id":"$SERIAL_charging_limit","icon":"mdi:battery-arrow-up-outline","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.charging_limit }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"charging_limit\": {{ value }}}","state_class":"measurement","unit_of_measurement":"%","mode":"slider","step":1,"min":70,"max":100}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/number/nexa_$SERIAL/DischargeLimit/config"),
		r.Replace(`{"name":"Discharge Limit","unique_id":"$SERIAL_discharge_limit","icon":"mdi:battery-arrow-down-outline","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.discharge_limit }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"discharge_limit\": {{ value }}}","state_class":"measurement","unit_of_measurement":"%","mode":"slider","step":1,"min":0,"max":30}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/number/nexa_$SERIAL/AntiBackflowPowerPercentage/config"),
		r.Replace(`{"name":"Anti Backflow Power Percentage","unique_id":"$SERIAL_anti_backflow_power_percentage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.anti_backflow_power_percentage }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"anti_backflow_power_percentage\": {{ value }}}","state_class":"measurement","unit_of_measurement":"%","mode":"slider","step":1,"min":0,"max":100}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/number/nexa_$SERIAL/DefaultACOutputPower/config"),
		r.Replace(`{"name":"Default AC Output Power","unique_id":"$SERIAL_default_output_w","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.default_output_w }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"default_output_w\": {{ value }}}","state_class":"measurement","unit_of_measurement":"W","mode":"slider","step":1,"min":0,"max":1000}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/DefaultMode/config"),
		r.Replace(`{"name":"Default Mode","unique_id":"$SERIAL_default_mode","device_class":"enum","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.default_mode }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"default_mode\": \"{{ value }}\"}","options":["load_first","battery_first","smart_self_use"],"component":"select"}`))

	mockClient.OnPublish(
		r.Replace("homeassistant/binary_sensor/nexa_$SERIAL/Connectivity/config"),
		r.Replace(`{"name":"Connectivity","unique_id":"$SERIAL_connectivity","device_class":"connectivity","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ 'offline' if value_json.status == 'offline' else 'online' }}","payload_off":"offline","payload_on":"online"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/binary_sensor/nexa_$SERIAL/Heating/config"),
		r.Replace(`{"name":"Heating","unique_id":"$SERIAL_heating","icon":"mdi:heat-wave","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL","value_template":"{{ 'heating' if value_json.status == 'heating' else 'not-heating' }}","payload_off":"not-heating","payload_on":"heating"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/binary_sensor/nexa_$SERIAL/APIHealth/config"),
		r.Replace(`{"name":"API Health","unique_id":"$SERIAL_api_health","device_class":"connectivity","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/health","value_template":"{{ value_json.status }}","payload_off":"error","payload_on":"ok"}`))
}

func setupSwitchTopics(mockClient *MockMqttClient, serial string) {
	r := strings.NewReplacer("$SERIAL", serial)
	mockClient.OnPublish(
		r.Replace("homeassistant/switch/nexa_$SERIAL/AllowGridCharging/config"),
		r.Replace(`{"name":"AllowGridCharging","unique_id":"$SERIAL_allow_grid_charging","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.allow_grid_charging }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"allow_grid_charging\": \"{{ value }}\"}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/switch/nexa_$SERIAL/GridConnectionControl/config"),
		r.Replace(`{"name":"GridConnectionControl","unique_id":"$SERIAL_grid_connection_control","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.grid_connection_control }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"grid_connection_control\": \"{{ value }}\"}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/switch/nexa_$SERIAL/AcCouplePowerControl/config"),
		r.Replace(`{"name":"AcCouplePowerControl","unique_id":"$SERIAL_ac_couple_power_control","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.ac_couple_power_control }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"ac_couple_power_control\": \"{{ value }}\"}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/switch/nexa_$SERIAL/LightLoadEnable/config"),
		r.Replace(`{"name":"LightLoadEnable","unique_id":"$SERIAL_light_load_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.light_load_enable }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"light_load_enable\": \"{{ value }}\"}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/switch/nexa_$SERIAL/NeverPowerOff/config"),
		r.Replace(`{"name":"NeverPowerOff","unique_id":"$SERIAL_never_power_off","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.never_power_off }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"never_power_off\": \"{{ value }}\"}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/switch/nexa_$SERIAL/AntiBackflowEnable/config"),
		r.Replace(`{"name":"AntiBackflowEnable","unique_id":"$SERIAL_anti_backflow_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.anti_backflow_enable }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"anti_backflow_enable\": \"{{ value }}\"}"}`))
}

func setupSwitchTopicsAsSelect(mockClient *MockMqttClient, serial string) {
	r := strings.NewReplacer("$SERIAL", serial)
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/AllowGridCharging/config"),
		r.Replace(`{"name":"AllowGridCharging","unique_id":"$SERIAL_allow_grid_charging","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.allow_grid_charging }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"allow_grid_charging\": \"{{ value }}\"}","options":["OFF","ON"]}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/GridConnectionControl/config"),
		r.Replace(`{"name":"GridConnectionControl","unique_id":"$SERIAL_grid_connection_control","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.grid_connection_control }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"grid_connection_control\": \"{{ value }}\"}","options":["OFF","ON"]}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/AcCouplePowerControl/config"),
		r.Replace(`{"name":"AcCouplePowerControl","unique_id":"$SERIAL_ac_couple_power_control","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.ac_couple_power_control }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"ac_couple_power_control\": \"{{ value }}\"}","options":["OFF","ON"]}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/LightLoadEnable/config"),
		r.Replace(`{"name":"LightLoadEnable","unique_id":"$SERIAL_light_load_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.light_load_enable }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"light_load_enable\": \"{{ value }}\"}","options":["OFF","ON"]}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/NeverPowerOff/config"),
		r.Replace(`{"name":"NeverPowerOff","unique_id":"$SERIAL_never_power_off","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.never_power_off }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"never_power_off\": \"{{ value }}\"}","options":["OFF","ON"]}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/select/nexa_$SERIAL/AntiBackflowEnable/config"),
		r.Replace(`{"name":"AntiBackflowEnable","unique_id":"$SERIAL_anti_backflow_enable","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/parameters","value_template":"{{ value_json.anti_backflow_enable }}","command_topic":"test/$SERIAL/parameters/set","command_template":"{\"anti_backflow_enable\": \"{{ value }}\"}","options":["OFF","ON"]}`))
}

func setupBatteryTopics(mockClient *MockMqttClient, serial string, name string) {
	r := strings.NewReplacer("$BAT", name, "$SERIAL", serial)
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$BATTimestamp/config"),
		r.Replace(`{"name":"$BAT Timestamp","unique_id":"$SERIAL_$BAT_time","device_class":"timestamp","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$BAT","value_template":"{{ value_json.time }}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$BATSoC/config"),
		r.Replace(`{"name":"$BAT SoC","unique_id":"$SERIAL_$BAT_soc","device_class":"battery","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$BAT","value_template":"{{ value_json.soc }}","state_class":"measurement","unit_of_measurement":"%"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$BATTemperature/config"),
		r.Replace(`{"name":"$BAT Temperature","unique_id":"$SERIAL_$BAT_temp","device_class":"temperature","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$BAT","value_template":"{{ value_json.temp }}","state_class":"measurement","unit_of_measurement":"°C"}`))
}

func setupPVTopics(mockClient *MockMqttClient, serial string, name string) {
	r := strings.NewReplacer("$PV", name, "$SERIAL", serial)
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$PVTimestamp/config"),
		r.Replace(`{"name":"$PV Timestamp","unique_id":"$SERIAL_$PV_time","device_class":"timestamp","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$PV","value_template":"{{ value_json.time }}"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$PVVoltage/config"),
		r.Replace(`{"name":"$PV Voltage","unique_id":"$SERIAL_$PV_voltage","device_class":"voltage","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$PV","value_template":"{{ value_json.voltage }}","state_class":"measurement","unit_of_measurement":"V"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$PVCurrent/config"),
		r.Replace(`{"name":"$PV Current","unique_id":"$SERIAL_$PV_current","device_class":"current","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$PV","value_template":"{{ value_json.current }}","state_class":"measurement","unit_of_measurement":"A"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$PVPower/config"),
		r.Replace(`{"name":"$PV Power","unique_id":"$SERIAL_$PV_power","device_class":"power","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$PV","value_template":"{{ (value_json.voltage | float * value_json.current | float) | round(2) if is_number(value_json.voltage) and is_number(value_json.current) else none }}","state_class":"measurement","unit_of_measurement":"W"}`))
	mockClient.OnPublish(
		r.Replace("homeassistant/sensor/nexa_$SERIAL/$PVTemperature/config"),
		r.Replace(`{"name":"$PV Temperature","unique_id":"$SERIAL_$PV_temp","device_class":"temperature","device":{"identifiers":["nexa_$SERIAL"],"manufacturer":"Growatt","serial_number":"$SERIAL"},"origin":{"name":"nexa-mqtt","sw_version":"version","support_url":"https://github.com/mgerczuk/nexa-mqtt"},"availability_topic":"test/availability","state_topic":"test/$SERIAL/$PV","value_template":"{{ value_json.temp }}","state_class":"measurement","unit_of_measurement":"°C"}`))
}

func TestMarshalSensorDiscoveryCTAvailability(t *testing.T) {
	for _, tc := range []struct {
		id string
		ct bool
	}{
		{"device123_smartmeter_ctSelfPower", true},
		{"device123_smartmeter_ctFlag", false},
		{"device123_household_load", false},
	} {
		t.Run(tc.id, func(t *testing.T) {
			sensor := Sensor{UniqueId: tc.id, AvailabilityTopic: "test/availability", StateTopic: "test/device123/smartmeter"}
			raw, err := marshalSensorDiscovery(sensor)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Global string `json:"availability_topic"`
				Mode string `json:"availability_mode"`
				Availability []struct {
					Topic string `json:"topic"`
					Template string `json:"value_template"`
				} `json:"availability"`
			}
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatal(err)
			}
			if !tc.ct {
				if got.Global != sensor.AvailabilityTopic || got.Mode != "" || len(got.Availability) != 0 {
					t.Fatalf("unexpected availability for ordinary sensor: %s", raw)
				}
				return
			}
			if got.Global != "" || got.Mode != "all" || len(got.Availability) != 2 {
				t.Fatalf("invalid CT availability: %s", raw)
			}
			if got.Availability[0].Topic != sensor.AvailabilityTopic || got.Availability[1].Topic != sensor.StateTopic {
				t.Fatalf("incorrect availability topics: %s", raw)
			}
			if got.Availability[1].Template != "{{ 'online' if value_json.ctFlag is defined and value_json.ctFlag is not boolean and value_json.ctFlag == 1 and value_json.ctSelfPower is defined and value_json.ctSelfPower is not boolean and is_number(value_json.ctSelfPower) else 'offline' }}" {
				t.Fatalf("incorrect CT validity template: %s", raw)
			}
		})
	}
}
