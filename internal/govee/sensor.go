package govee

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// SensorSample is one stored reading from the cloud sensor history.
//
// Time is the sample stamp in epoch milliseconds. Tem and Hum arrive as
// hundredths (2150 is 21.50 C, 4500 is 45.00 %RH). Gateway-bridged sensors
// have been seen on other scales, so callers keep the raw integers too.
type SensorSample struct {
	Tem  *int64 `json:"tem,omitempty"`
	Hum  *int64 `json:"hum,omitempty"`
	Time int64  `json:"time"`
}

// SensorHistoryResponse is the POST /th/rest/devices/v1/data/load body. This
// route answers without the usual data envelope: status, message, index and
// datas sit at the top level. Index is the cursor for the next page.
type SensorHistoryResponse struct {
	Status  int            `json:"status"`
	Message string         `json:"message"`
	Index   int64          `json:"index"`
	Datas   []SensorSample `json:"datas"`
}

// SensorHistory reads stored sensor samples from the account API.
//
// Verified live 2026-12-08 against app2.govee.com with an app session. A
// device with no stored history answers {"datas":[],"index":0,"status":200}
// rather than an error, so an empty result is not a failure.
func (a *App) SensorHistory(ctx context.Context, device, sku string, index int64, limit int) (*SensorHistoryResponse, error) {
	body := map[string]any{"device": device, "sku": sku, "index": index, "limit": limit}
	data, err := a.Do(ctx, http.MethodPost, "/th/rest/devices/v1/data/load", nil, body)
	if err != nil {
		return nil, err
	}
	var out SensorHistoryResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// LastDeviceData is the cached last reading the account device list carries
// in deviceExt.lastDeviceData. Which fields appear depends on the SKU.
//
// LastTime is the timestamp Govee stores with the reading. Whether it is the
// device sample time or the cloud ingest time is what SensorHistory exists to
// settle: compare it with the newest SensorHistory sample.
type LastDeviceData struct {
	Online        *bool  `json:"online,omitempty"`
	GatewayOnline *bool  `json:"gwonline,omitempty"`
	Tem           *int64 `json:"tem,omitempty"`
	Hum           *int64 `json:"hum,omitempty"`
	LastTime      int64  `json:"lastTime,omitempty"`
	LogTime       int64  `json:"logTime,omitempty"`
	AvgDayTem     *int64 `json:"avgDayTem,omitempty"`
	AvgDayHum     *int64 `json:"avgDayHum,omitempty"`
	Battery       *int64 `json:"battery,omitempty"`
}

// DeviceSettings holds the cached settings the list carries in
// deviceExt.deviceSettings. UploadRate is the device reporting interval in
// minutes, so it sets the expected gap between lastTime values.
type DeviceSettings struct {
	UploadRate *int64 `json:"uploadRate,omitempty"`
	Battery    *int64 `json:"battery,omitempty"`
	Fahrenheit *bool  `json:"fahOpen,omitempty"`
}

// DeviceLastData is one device with its decoded cached account-side reading.
type DeviceLastData struct {
	Device   Device
	LastData LastDeviceData
	Settings DeviceSettings
}

// LastData finds one device in the app list and decodes the cached
// lastDeviceData and deviceSettings blobs. Both are JSON strings inside the
// deviceExt object, so they need a second decode pass.
func (a *App) LastData(ctx context.Context, device string) (*DeviceLastData, error) {
	list, err := a.DeviceList(ctx)
	if err != nil {
		return nil, err
	}
	for _, d := range list.Devices {
		if !strings.EqualFold(d.Device, device) {
			continue
		}
		var ext struct {
			LastDeviceData string `json:"lastDeviceData"`
			DeviceSettings string `json:"deviceSettings"`
		}
		if len(d.DeviceExt) > 0 {
			if err := json.Unmarshal(d.DeviceExt, &ext); err != nil {
				return nil, fmt.Errorf("app: decode deviceExt for %s: %w", device, err)
			}
		}
		out := &DeviceLastData{Device: d}
		if ext.LastDeviceData != "" {
			if err := json.Unmarshal([]byte(ext.LastDeviceData), &out.LastData); err != nil {
				return nil, fmt.Errorf("app: decode lastDeviceData for %s: %w", device, err)
			}
		}
		if ext.DeviceSettings != "" {
			if err := json.Unmarshal([]byte(ext.DeviceSettings), &out.Settings); err != nil {
				return nil, fmt.Errorf("app: decode deviceSettings for %s: %w", device, err)
			}
		}
		return out, nil
	}
	return nil, &Error{Message: "device not in app list: " + device}
}
