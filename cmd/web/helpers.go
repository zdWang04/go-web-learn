package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
)

// 统统注入，把错误统一管理

func (app *application) serverError(w http.ResponseWriter, err error) {
	// 服务器错误，包含代码调试信息
	// w 为参数是为了向响应错误请求，err 为参数是为了服务器本机记录
	tarce := fmt.Sprintf("%s\n%s", err.Error(), debug.Stack())
	app.errorLog.Output(2, tarce) // 最多两层

	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError) // 给客户端看的
}

func (app *application) clientError(w http.ResponseWriter, status int) {
	// 客户端错误，针对不良访问
	http.Error(w, http.StatusText(status), status) // 给客户端看的
}

func (app *application) notFound(w http.ResponseWriter) {
	// 最常用的notFound从clientError中特例出来
	app.clientError(w, http.StatusNotFound) // 给客户端看的
}
