package main

import (
	"database/sql"
	"flag"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	models "github.com/zdWang04/go-web-learn/internal/models"
)

type application struct { // logger in dependcy injection
	errorLog *log.Logger
	infoLog  *log.Logger
	snippets *models.SnippetModel
}

func main() {
	// 初始化 logger
	infoLog := log.New(os.Stdout, "[INFO]\t", log.LstdFlags)
	errorLog := log.New(os.Stderr, "[ERROR]\t", log.LstdFlags|log.Lshortfile) // flag addr := flag.String("addr", ":4000", "HTTP address")

	addr := flag.String("addr", ":4000", "set the listening port")
	infoLog.Printf("server on %s", *addr)
	dsn := flag.String("dsn", "web:pass@/snippetbox?parseTime=true", "mysql database source name")
	flag.Parse()
	// 连接数据库
	db, err := openDB(*dsn)
	if err != nil {
		errorLog.Print(err.Error())
		return
	}
	defer db.Close()
	infoLog.Printf("connect on db:\n%s", *dsn) // 连接成功输出日志

	// app
	app := &application{
		infoLog:  infoLog,
		errorLog: errorLog,
		snippets: &models.SnippetModel{DB: db},
	}

	// 服务配置
	srv := &http.Server{
		Addr:     *addr,        // port
		ErrorLog: app.errorLog, // error logger
		Handler:  app.routes(), // router
	}

	err = srv.ListenAndServe()
	infoLog.Printf("server on :\t%s", *addr)
	errorLog.Fatal(err)
}

func openDB(dsn string) (*sql.DB, error) {
	// 连接mysql,并测试连接
	db, err := sql.Open("mysql", dsn)

	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, err

}
