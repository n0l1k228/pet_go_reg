package httpcoffe

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	sqlcoffe "pet_go/sql_coffe"
	sj "pet_go/structJson"

	"github.com/jackc/pgx/v5"
)

var Ctx = context.Background()
var Conn *pgx.Conn

func Registration(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")

	var RegData sj.User
	if err := json.NewDecoder(r.Body).Decode(&RegData); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	fmt.Println(RegData)

	if err := sqlcoffe.Reg(Ctx, Conn, RegData); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	json.NewEncoder(w).Encode(RegData)
}

func Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("content-type", "application/json")

	var LogUser sj.User
	if err := json.NewDecoder(r.Body).Decode(&LogUser); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	exist, err, pass := sqlcoffe.Log(Ctx, Conn, LogUser)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Println("чота")
		return
	}
	if exist {
		if LogUser.Password == pass {
			w.WriteHeader(http.StatusOK)
			fmt.Println("вы вошли в аккаунт")
			return
		} else {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Println("не верный пароль")
			return
		}
	}

}
