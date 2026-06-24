package server

import (
	"go-stock/backend/logger"
	"net/http"
)

func StartStockMetaStaticServer(port string) {
	// 静态文件目录指向 static/stock_meta
	fs := http.FileServer(http.Dir("./static/stock_meta"))
	http.Handle("/go-stock/", http.StripPrefix("/go-stock/", fs))
	logger.SugaredLogger.Infof("本地股票元数据服务启动：http://127.0.0.1:%s", port)
	err := http.ListenAndServe("127.0.0.1:"+port, nil)
	if err != nil {
		logger.SugaredLogger.Fatal("静态服务启动失败:", err)
	}
}
