package dto

type Response[T any] struct {
	Code    int `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func CreateResponseError(code int, message string) Response[any] {
	return Response[any]{
		Code:    code,
		Message: message,
		Data:    nil,
	}
}

func CreateResponseSuccess[T any](code int,	 data T) Response[T] {
	return Response[T]{
		Code:    code,
		Message: "success",
		Data:    data,
	}
}