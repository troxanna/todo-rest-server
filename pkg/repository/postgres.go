package repository

import (
	"fmt"

	sqlx "github.com/jmoiron/sqlx"
	todo "github.com/troxanna/todo-rest-server/pkg"
	_ "github.com/lib/pq"
)

type Config struct {
	Host		string
	Port		string
	Username	string
	Password	string 
	DBName		string
	SSLMode		string
}

func NewPostgresDB(cfg Config) (*sqlx.DB, error) {
	db, err := sqlx.Open("postgres", fmt.Sprintf("host=%s port=%s user=%s dbname=%s sslmode=%s password=%s", 
				cfg.Host, cfg.Port, cfg.Username, cfg.DBName, cfg.SSLMode, cfg.Password))
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return db, nil
}

func GetListsFromDB(db *sqlx.DB) ([]todo.TasksList, error) {
	rows, err := db.Query("select id, title, description from lists")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	lists := make([]todo.TasksList, 0)
	for rows.Next() {
		list := todo.TasksList{}
		if err = rows.Scan(&list.Id, &list.Title, &list.Description); err != nil {
			return nil, err
		}
		lists = append(lists, list)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return lists, err
}