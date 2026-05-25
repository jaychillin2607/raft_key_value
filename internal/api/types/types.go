package types

type GetRequest struct {
	Key string `json:"key"`
}

type GetResponse struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type SetRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type DeleteRequest struct {
	Key string `json:"key"`
}

type SizeResponse struct {
	Size int `json:"size"`
}
