package set

type UpsertTechnologyRequest struct {
	Name string   `json:"name"`
	Data []string `json:"data"`
}
