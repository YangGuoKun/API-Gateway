package main

import "net/http"

// 临时后端服务代码（新建文件user-server.go）

func main() {
	http.HandleFunc("/info", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"port":8085,"name":"test user","id":1}`))
	})
	http.ListenAndServe(":8085", nil)
}
