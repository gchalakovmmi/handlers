package handlers

import (
	"os"
	"context"
	"net/http"
	"github.com/jackc/pgx/v5"
)

func Connect() (*pgx.Conn, error) {
	containerName := os.Getenv("POSTGRES_CONTAINER_NAME")
	port := os.Getenv("POSTGRES_PORT")

	user := os.Getenv("POSTGRES_USER")
	pass := os.Getenv("POSTGRES_PASSWORD")
	schema := os.Getenv("POSTGRES_DB")

	url := "postgres://" + user + ":" + pass + "@" + containerName + ":" + port + "/" + schema

	conn, err := pgx.Connect(context.Background(), url)
	return conn, err
}

func WithDB(handler func(w http.ResponseWriter, r *http.Request, conn *pgx.Conn)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := Connect()
		if err != nil {
			// fmt.Println(err) !! Add my custom logging solution here
			http.Redirect(w, r, "/err?error=databaseError", http.StatusSeeOther)
			return
		}
		defer conn.Close(context.Background())

		handler(w, r, conn)
	}
}
