package govee

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
)

// Saved DIY scenes live behind two app-API endpoints. Both need the device
// goodsType from the app device list; a wrong value comes back as the generic
// "service is busy please try again later" 500 rather than a useful message.
//
//	GET  /bff-app/v1/diy/groups/list?sku=<sku>   scene folders (group -1 is the app "Default")
//	POST /bff-app/v1/diy/effect-detail           one scene; type 2 returns the stored program
//	POST /bff-app/v1/diy/effect-strs             effectStr for many scenes at once
//
// The official OpenAPI only publishes the scene id and name, through the
// dynamic_scene capability options, so ids come from there and colour data
// comes from effect-detail.

// DiyGroup is one DIY scene folder.
type DiyGroup struct {
	GroupID   int    `json:"groupId"`
	GroupName string `json:"groupName"`
	Device    string `json:"device,omitempty"`
	Sku       string `json:"sku,omitempty"`
}

// DiyRef is a DIY scene name and id pair from the official API.
type DiyRef struct {
	Name string `json:"name"`
	ID   int    `json:"diyId"`
}

// DiyProgram is a decoded DIY scene program (the effectStr blob).
//
// Layout, live-verified on an H706C on 29 Nov 2026:
//
//	[0]      0x00
//	[1:3]    effect family and variant; meaning not established
//	[3]      speed, 0-100, matches the app Speed slider
//	[4]      N, byte length of the colour table that follows
//	[5:5+N]  N/3 RGB triplets in scene order
//
// Cross-checks against the app UI: "RedGreenWhite" decodes to #FF0000
// #00FF00 #FFFFFF and "GO PIRATES" to #5C0084 #ECCB00.
type DiyProgram struct {
	Header []byte   `json:"header"`
	Speed  int      `json:"speed"`
	Colors []string `json:"colors"`
	Tail   []byte   `json:"tail,omitempty"`
}

// DiyScene is one saved DIY scene with its program decoded.
type DiyScene struct {
	DiyID      int        `json:"diyId"`
	EffectID   int        `json:"effectId"`
	Name       string     `json:"name"`
	DiyCode    int        `json:"diyCode"`
	EffectCode []int      `json:"effectCode,omitempty"`
	GifID      int        `json:"gifId"`
	EffectStr  string     `json:"effectStr"`
	Raw        string     `json:"raw"`
	Program    DiyProgram `json:"program"`
	CreateTime int64      `json:"createTime,omitempty"`
	UpdateTime int64      `json:"updateTime,omitempty"`
}

// DecodeDiyProgram decodes the raw bytes of a DIY scene effectStr.
func DecodeDiyProgram(raw []byte) (DiyProgram, error) {
	var p DiyProgram
	if len(raw) < 6 {
		return p, fmt.Errorf("diy effect payload is too short (%d bytes)", len(raw))
	}
	n := int(raw[4])
	if n < 3 || 5+n > len(raw) {
		return p, fmt.Errorf("diy effect colour table length %d does not fit %d payload bytes", n, len(raw)-5)
	}
	p.Header = raw[:4]
	p.Speed = int(raw[3])
	for i := 0; i+3 <= n; i += 3 {
		p.Colors = append(p.Colors, fmt.Sprintf("#%02X%02X%02X", raw[5+i], raw[6+i], raw[7+i]))
	}
	if tail := raw[5+n:]; len(tail) > 0 {
		p.Tail = tail
	}
	return p, nil
}

// DecodeDiyEffectStr decodes the base64 effectStr of a saved DIY scene.
func DecodeDiyEffectStr(effect string) (DiyProgram, []byte, error) {
	raw, err := base64.StdEncoding.DecodeString(effect)
	if err != nil {
		return DiyProgram{}, nil, fmt.Errorf("diy effect payload is not base64: %w", err)
	}
	p, err := DecodeDiyProgram(raw)
	return p, raw, err
}

// DiySceneOptions extracts the saved DIY scene names and ids that the official
// API publishes in the dynamic_scene capability options.
func DiySceneOptions(res *OpenAPISceneResult) []DiyRef {
	var refs []DiyRef
	if res == nil {
		return nil
	}
	for _, dev := range res.DeviceData() {
		if dev == nil {
			continue
		}
		for _, cap := range dev.Capabilities {
			if len(cap.Parameters) == 0 {
				continue
			}
			var params struct {
				Options []struct {
					Name  string `json:"name"`
					Value int    `json:"value"`
				} `json:"options"`
			}
			if err := json.Unmarshal(cap.Parameters, &params); err != nil {
				continue
			}
			for _, opt := range params.Options {
				refs = append(refs, DiyRef{Name: opt.Name, ID: opt.Value})
			}
		}
	}
	return refs
}

type diyGroupListData struct {
	Groups []DiyGroup `json:"groups"`
}

type diyDetailRequest struct {
	Sku       string `json:"sku"`
	Device    string `json:"device"`
	GoodsType int    `json:"goodsType"`
	DiyID     int    `json:"diyId"`
	EffectID  int    `json:"effectId"`
	Type      int    `json:"type"`
}

type diyDetailValue struct {
	DiyID      int    `json:"diyId"`
	EffectID   int    `json:"effectId"`
	Name       string `json:"diyName"`
	DiyCode    int    `json:"diyCode"`
	CreateTime int64  `json:"createTime"`
	UpdateTime int64  `json:"updateTime"`
	EffectStr  string
	EffectCode []int `json:"effectCode"`
	GifID      int   `json:"gifId"`
}

func (v *diyDetailValue) UnmarshalJSON(data []byte) error {
	var raw struct {
		DiyID      int             `json:"diyId"`
		EffectID   int             `json:"effectId"`
		DiyName    string          `json:"diyName"`
		Name       string          `json:"name"`
		DiyCode    int             `json:"diyCode"`
		CreateTime int64           `json:"createTime"`
		UpdateTime int64           `json:"updateTime"`
		EffectStr  json.RawMessage `json:"effectStr"`
		EffectCode json.RawMessage `json:"effectCode"`
		GifID      int             `json:"gifId"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	v.DiyID, v.EffectID = raw.DiyID, raw.EffectID
	v.Name = raw.DiyName
	if v.Name == "" {
		v.Name = raw.Name
	}
	v.DiyCode = raw.DiyCode
	v.CreateTime, v.UpdateTime = raw.CreateTime, raw.UpdateTime
	v.GifID = raw.GifID
	if len(raw.EffectStr) > 0 {
		// effectStr is a string on the H706C; some builds send an array of
		// per-segment blobs instead.
		var one string
		if err := json.Unmarshal(raw.EffectStr, &one); err == nil {
			v.EffectStr = one
		} else {
			var list []string
			if err := json.Unmarshal(raw.EffectStr, &list); err == nil && len(list) > 0 {
				v.EffectStr = list[0]
			}
		}
	}
	if len(raw.EffectCode) > 0 {
		// effectCode is an array on the H706C and a scalar on some builds.
		var list []int
		if err := json.Unmarshal(raw.EffectCode, &list); err == nil {
			v.EffectCode = list
		} else {
			var one int
			if err := json.Unmarshal(raw.EffectCode, &one); err == nil {
				v.EffectCode = []int{one}
			}
		}
	}
	return nil
}

type diyDetailData struct {
	Type     int             `json:"type"`
	ModeType int             `json:"modeType"`
	Scene    json.RawMessage `json:"scene"`
	DiyValue *diyDetailValue `json:"diyValue"`
}

// DiyGroups lists the DIY scene folders of one SKU.
func (a *App) DiyGroups(ctx context.Context, sku string) ([]DiyGroup, error) {
	q := map[string][]string{"sku": {sku}}
	data, err := a.Do(ctx, http.MethodGet, "/bff-app/v1/diy/groups/list", q, nil)
	if err != nil {
		return nil, err
	}
	var env Envelope[diyGroupListData]
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, err
	}
	if err := env.Err(); err != nil {
		return nil, err
	}
	return env.Data.Groups, nil
}

// DeviceGoodsType resolves the goodsType the DIY endpoints require for one
// device. The official API does not publish it.
func (a *App) DeviceGoodsType(ctx context.Context, sku, device string) (int, error) {
	list, err := a.DeviceList(ctx)
	if err != nil {
		return 0, err
	}
	for _, d := range list.Devices {
		if d.Sku == sku && d.Device == device {
			return d.GoodsType, nil
		}
	}
	return 0, fmt.Errorf("govee: %s (%s) is not in the app device list", device, sku)
}

// DiyScene reads one saved DIY scene and decodes its stored program.
// Pass goodsType 0 to look it up from the app device list.
func (a *App) DiyScene(ctx context.Context, sku, device string, goodsType, diyID int) (*DiyScene, error) {
	var err error
	if goodsType == 0 {
		if goodsType, err = a.DeviceGoodsType(ctx, sku, device); err != nil {
			return nil, err
		}
	}
	body := diyDetailRequest{
		Sku: sku, Device: device, GoodsType: goodsType,
		DiyID: diyID, EffectID: diyID, Type: 2,
	}
	data, err := a.Do(ctx, http.MethodPost, "/bff-app/v1/diy/effect-detail", nil, body)
	if err != nil {
		return nil, err
	}
	var env struct {
		Status  int           `json:"status"`
		Message string        `json:"message"`
		Data    diyDetailData `json:"data"`
	}
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, err
	}
	if env.Status != 200 {
		return nil, &Error{Status: env.Status, Message: env.Message}
	}
	if env.Data.DiyValue == nil {
		return nil, fmt.Errorf("govee: diy scene %d returned no stored program", diyID)
	}
	v := env.Data.DiyValue
	program, raw, err := DecodeDiyEffectStr(v.EffectStr)
	if err != nil {
		return nil, err
	}
	return &DiyScene{
		DiyID:      v.DiyID,
		EffectID:   v.EffectID,
		Name:       v.Name,
		DiyCode:    v.DiyCode,
		EffectCode: v.EffectCode,
		GifID:      v.GifID,
		EffectStr:  v.EffectStr,
		Raw:        hex.EncodeToString(raw),
		Program:    program,
		CreateTime: v.CreateTime,
		UpdateTime: v.UpdateTime,
	}, nil
}

// DiyScenes reads every listed DIY scene of a device.
func (a *App) DiyScenes(ctx context.Context, sku, device string, refs []DiyRef) ([]DiyScene, error) {
	goodsType, err := a.DeviceGoodsType(ctx, sku, device)
	if err != nil {
		return nil, err
	}
	out := make([]DiyScene, 0, len(refs))
	for _, ref := range refs {
		scene, err := a.DiyScene(ctx, sku, device, goodsType, ref.ID)
		if err != nil {
			return nil, fmt.Errorf("diy scene %d (%s): %w", ref.ID, ref.Name, err)
		}
		if scene.Name == "" {
			scene.Name = ref.Name
		}
		out = append(out, *scene)
	}
	return out, nil
}

// DiyEffectStrs fetches the effectStr blob for many scenes in one call.
func (a *App) DiyEffectStrs(ctx context.Context, sku, device string, goodsType int, ids []int) (map[int]string, error) {
	if goodsType == 0 {
		var err error
		if goodsType, err = a.DeviceGoodsType(ctx, sku, device); err != nil {
			return nil, err
		}
	}
	body := struct {
		Sku       string `json:"sku"`
		Device    string `json:"device"`
		GoodsType int    `json:"goodsType"`
		EffectIDs []int  `json:"effectIds"`
	}{sku, device, goodsType, ids}
	data, err := a.Do(ctx, http.MethodPost, "/bff-app/v1/diy/effect-strs", nil, body)
	if err != nil {
		return nil, err
	}
	var env Envelope[[]struct {
		DiyID     int    `json:"diyId"`
		EffectStr string `json:"effectStr"`
	}]
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, err
	}
	if err := env.Err(); err != nil {
		return nil, err
	}
	out := make(map[int]string, len(env.Data))
	for _, item := range env.Data {
		out[item.DiyID] = item.EffectStr
	}
	return out, nil
}
