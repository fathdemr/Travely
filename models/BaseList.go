package models

type BaseList struct {
	Key   uint64 `json:"key"`
	Value string `json:"value"`
}

type BaseListS struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
