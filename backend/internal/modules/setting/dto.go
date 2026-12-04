package setting

import "encoding/json"

type settingItemResponse struct {
	Key      string   `json:"key"`
	Kind     Kind     `json:"kind"`
	Value    any      `json:"value"`
	IsSet    *bool    `json:"is_set,omitempty"`
	Default  any      `json:"default"`
	Min      *int     `json:"min,omitempty"`
	Max      *int     `json:"max,omitempty"`
	MaxLen   *int     `json:"max_length,omitempty"`
	Options  []string `json:"options,omitempty"`
	ReadOnly bool     `json:"read_only"`
	Public   bool     `json:"public"`
}

type settingGroupResponse struct {
	Group string                `json:"group"`
	Items []settingItemResponse `json:"items"`
}

type updateGroupRequest struct {
	Values map[string]json.RawMessage `json:"values"`
}

func toItem(view View) settingItemResponse {
	def := view.Definition
	item := settingItemResponse{
		Key: def.Key, Kind: def.Kind, Value: view.Value, Default: def.Default,
		Options: def.Options, ReadOnly: def.ReadOnly, Public: def.Public,
	}
	if def.Kind == KindSecret {
		isSet := view.IsSet
		item.IsSet = &isSet
		item.Default = nil
	}
	if def.Kind == KindInt {
		minValue, maxValue := def.Min, def.Max
		item.Min, item.Max = &minValue, &maxValue
	}
	if def.MaxLen > 0 {
		maxLen := def.MaxLen
		item.MaxLen = &maxLen
	}
	return item
}

func toGroup(group string, views []View) settingGroupResponse {
	items := make([]settingItemResponse, len(views))
	for i, view := range views {
		items[i] = toItem(view)
	}
	return settingGroupResponse{Group: group, Items: items}
}
