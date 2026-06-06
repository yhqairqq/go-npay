package common

type ApiResult[T any] struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func Ok[T any](data T) ApiResult[T] {
	return ApiResult[T]{Code: 0, Message: "success", Data: data}
}

func OkEmpty() ApiResult[any] {
	return ApiResult[any]{Code: 0, Message: "success", Data: nil}
}

func Fail(code int, message string) ApiResult[any] {
	return ApiResult[any]{Code: code, Message: message, Data: nil}
}
