package snapshot

type HostRecord struct {
	Hostname   string            `json:"hostname"`
	BoardModel string            `json:"board_model"`
	NicOuis    map[string]string `json:"nic_ouis"`
}

type FieldDelta struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
}

func Compare(a, b HostRecord) []FieldDelta {
	var deltas []FieldDelta
	if a.BoardModel != b.BoardModel {
		deltas = append(deltas, FieldDelta{Field: "board_model", Before: a.BoardModel, After: b.BoardModel})
	}
	for k, v := range b.NicOuis {
		if prev := a.NicOuis[k]; prev != v {
			deltas = append(deltas, FieldDelta{Field: "nic:" + k, Before: prev, After: v})
		}
	}
	return deltas
}
