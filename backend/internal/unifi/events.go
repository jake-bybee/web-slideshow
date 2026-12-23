package unifi

import "encoding/json"

type eventMessage struct {
	Type string `json:"type"`
	Item struct {
		Type             string   `json:"type"`
		Device           string   `json:"device"`
		End              *int64   `json:"end"`
		SmartDetectTypes []string `json:"smartDetectTypes"`
	} `json:"item"`
}

func ApproachingCamera(payload []byte) (string, bool) {
	var message eventMessage
	if err := json.Unmarshal(payload, &message); err != nil {
		return "", false
	}
	if message.Type != "add" && message.Type != "update" {
		return "", false
	}
	if message.Item.Type != "smartDetectZone" || message.Item.Device == "" || message.Item.End != nil {
		return "", false
	}
	for _, kind := range message.Item.SmartDetectTypes {
		if kind == "person" {
			return message.Item.Device, true
		}
	}
	return "", false
}
