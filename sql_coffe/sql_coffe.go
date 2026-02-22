package sqlcoffe

import (
	"context"
	"fmt"
	"os"
	sj "pet_go/structJson"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func ConnectingDataBase(ctx context.Context) (*pgx.Conn, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}
	connectPass := os.Getenv("CONN_WAY")
	conn, err := pgx.Connect(ctx, connectPass)
	if err != nil {
		return nil, err
	}
	return conn, err
}

func Reg(ctx context.Context, conn *pgx.Conn, user sj.User) error {
	sqlQuery := `
	INSERT INTO coffee_account (email, password)
	VALUES ($1, $2);
	`

	_, err := conn.Exec(ctx, sqlQuery, user.Email, user.Password)
	fmt.Println(err)
	return err
}

func Log(ctx context.Context, conn *pgx.Conn, user sj.User) (bool, error, string) {
	sqlQuery := `
	SELECT * FROM coffee_account
	`
	rows, err := conn.Query(ctx, sqlQuery)
	if err != nil {
		fmt.Println(err)
		return false, err, ""
	}
	defer rows.Close()

	for rows.Next() {
		var us sj.User
		err := rows.Scan(
			&us.ID,
			&us.Email,
			&us.Password,
		)
		if err != nil {
			fmt.Println(err, "scan")
			return false, err, ""
		}
		if us.Email == user.Email {
			fmt.Println(err, "нашел")
			return true, nil, us.Password
		}
	}
	return false, nil, ""
}
