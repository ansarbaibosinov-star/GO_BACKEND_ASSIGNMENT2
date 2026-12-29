package model

type DataRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type DataResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type ErrorResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}
type StatusResponse struct {
	Request       uint64 `json:"request"`
	Keys          int    `json:"keys"`
	UptimeSeconds uint64 `json:"uptime_seconds"`
}
type DeleteResponse struct {
	Key     string `json:"key"`
	Deleted bool   `json:"deleted"`
}
