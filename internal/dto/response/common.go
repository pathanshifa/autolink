package response

type SuccessResponse struct {
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func NewListResponse[T any](items []T) ListResponse[T] {
	return ListResponse[T]{Data: items, Count: len(items)}
}

type ListResponse[T any] struct {
	Data  []T `json:"data"`
	Count int `json:"count"`
}
