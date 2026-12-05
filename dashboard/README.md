# NEXA 2000 Dashboard (Deutsch)

Vollständiges Dashboard mit zehn Ansichten. Benötigt NEXA-MQTT mit den erweiterten Diagnose- und Smartmeter-Sensoren (mindestens Add-on 1.2.0-6).

## Installation (Vorschau)
1. In HACS die Frontend-Erweiterungen Mushroom, ApexCharts Card, Power Flow Card Plus und Stack In Card installieren und laden.
2. Dieses Repository als ZIP herunterladen und entpacken.
3. Python 3 mit Tkinter installieren, einmal `python -m pip install websockets` ausführen.
4. `dashboard/install.py` starten. HA-URL, temporär verwendetes langlebiges Admin-Zugriffstoken und erkannten NEXA-Entitätspräfix auswählen. Installation bestätigen.
5. Token nach Verwendung in Home Assistant widerrufen. Nur vertrauenswürdige lokale Netze oder HTTPS verwenden.

Der Installer läuft lokal, speichert keine Tokens und überschreibt keine vorhandenen Dashboards. Bei einem Fehler nach der Erstellung kann ein leeres Dashboard zurückbleiben. Die Installation ist noch nicht auf einer separaten HA-Instanz getestet. Keine automatische HACS-Installation.

## Manuell
dashboard.json ist eine JSON-Datei (auch gültige YAML-Syntax). __NEXA_PREFIX__ durch den eigenen Entitätspräfix ersetzen, dann in ein neues Dashboard über den Rohkonfigurationseditor einfügen. Standardpfad nexa-2000 verwenden oder Navigationspfade entsprechend anpassen.

Historische Daten sind abhängig von Recorder-Aufbewahrung. RSSI-Diagramme haben eine feste Skala -90 bis -40 dBm.
