package pkg

// import (
// 	"database/sql"
// 	"errors"
// 	"fmt"
// 	"log"

// 	"github.com/google/uuid"
// 	_ "github.com/lib/pq"
// )

// func StartDB(){
// 	db, err := sql.Open("postgres", "host=localhost port=5432 user=anevodchikova dbname=todo sslmode=disable password=Nevodchikova123")
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	connectDB(db)
// 	fmt.Printf("CONNECTED")
// 	defer db.Close()
// }

// func connectDB(db *sql.DB){
// 	if err := db.Ping(); err != nil {
// 		log.Fatal(err)
// 	}

// 	// err := InsertUserInDB(db, User{
// 	// 	Username: "alex",
// 	// 	Email: "alex228@gmail.com",
// 	// })
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }

// 	// err := DeleteUserFromDB(db, "f23c39b6-7286-4d0d-8520-71a10bc96e4a")
// 	// if err != nil {
// 	// 	log.Fatal(err)
// 	// }

// 	users, err := GetUsersFromDB(db)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	for _, u := range users {
// 		fmt.Println(u)
// 	}

// 	user, err := GetUserByIDFromDB(db, "abeeb6e5-2ea4-4504-b712-c13e4b3520db")
// 	if err != nil {
// 		if errors.Is(err, sql.ErrNoRows) {
// 			log.Println("Row not found")
// 		}
// 		log.Fatal(err)
// 	}
// 	fmt.Println(user)
// }

// func GetUsersFromDB(db *sql.DB) ([]User, error) {
// 	rows, err := db.Query("select id, username, email from users")
// 	if err != nil {
// 		return nil, err
// 	}
// 	defer rows.Close()

// 	users := make([]User, 0)
// 	for rows.Next() {
// 		u := User{}
// 		if err = rows.Scan(&u.ID, &u.Username, &u.Email); err != nil {
// 			return nil, err
// 		}
// 		users = append(users, u)
// 	}

// 	if err = rows.Err(); err != nil {
// 		return nil, err
// 	}

// 	return users, err
// }

// func GetUserByIDFromDB(db *sql.DB, id string) (User, error) {
// 	var u User
// 	uuid, err := uuid.Parse(id) 
// 	if err != nil {
// 		return u, err
// 	}
// 	err = db.QueryRow("select id, username, email from users where id = $1", uuid).
// 	Scan(&u.ID, &u.Username, &u.Email)
// 	return u, err
// }

// func InsertUserInDB(db *sql.DB, u User) (error) {
// 	users, err := GetUsersFromDB(db)
// 	if err != nil {
// 		return err
// 	}
// 	currentPasswordCount := len(users) + 1

// 	_, err = db.Exec("insert into users (username, email, password_hash) values ($1, $2, $3)", 
// 	u.Username, u.Email, fmt.Sprintf("password_hash_%d", currentPasswordCount))
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

// func DeleteUserFromDB(db *sql.DB, id string) (error) {
// 	_, err := db.Exec("delete from users where id = $1", id)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }