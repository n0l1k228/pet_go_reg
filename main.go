package main

import (
	"net/http"
	httpcoffe "pet_go/http_coffe"
	sqlcoffe "pet_go/sql_coffe"
)

func main() {
	conn, err := sqlcoffe.ConnectingDataBase(httpcoffe.Ctx)
	if err != nil {
		panic(err)
	}
	httpcoffe.Conn = conn

	http.HandleFunc("/reg", httpcoffe.Registration)
	http.HandleFunc("/log", httpcoffe.Login)

	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}

}
