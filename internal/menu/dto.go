package menu

type MenuItem struct {
	ID          int64  `json:"id"`
	CategoryID  int64  `json:"category_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	IsAvailable bool   `json:"is_available"`
}

type MenuCategory struct {
	ID    int64              `json:"id"`
	Name  string             `json:"name"`
	Items []MenuItem `json:"items"`
}

type MenuResponse struct {
	Categories []MenuCategory `json:"categories"`
}

type UpdateAvailabilityRequest struct {
	IsAvailable bool `json:"is_available"`
}
