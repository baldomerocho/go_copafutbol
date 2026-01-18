package dtos

type BaseResponse[T any] struct {
	Data    T           `json:"data"`
	Message string      `json:"message"`
	Meta    interface{} `json:"meta,omitempty"`
}

func NewResponse[T any](data T, message string, meta interface{}) BaseResponse[T] {
	return BaseResponse[T]{
		Data:    data,
		Message: message,
		Meta:    meta,
	}
}
