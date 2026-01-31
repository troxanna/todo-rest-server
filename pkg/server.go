package pkg

import (
	"context"
	// "encoding/json"
	// "io"
	// "log"
	"net/http"
	"time"

	// "github.com/google/uuid"
)

type Server struct {
	httpServer *http.Server
}

func (s *Server) Run (port string, handler http.Handler) error {
	s.httpServer = &http.Server{
		Addr: ":" + port,
		Handler: handler,
		MaxHeaderBytes: 1 << 20,
		ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown (ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// type User struct {
// 	ID	uuid.UUID	`json:"id"`
// 	Username	string	`json:"username"`
// 	Email	string	`json:"email"`
// }

// var (
// 	users = []User{
// 		{uuid.New(), "user1", "user1@mail.ru"},
// 		{uuid.New(), "user2", "user2@mail.ru"},
// 	}
// )


// func StartServer() {
// 	http.HandleFunc("/users", authMiddleware(loggerMiddleware(handleUsers)))

// 	if err := http.ListenAndServe(":8080", nil); err != nil {
// 		log.Fatal(err)
// 	}
// }

// // http.HandlerFunc type for func(http.ResponseWriter, *http.Request)
// func loggerMiddleware(next http.HandlerFunc) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		idFromCtx := r.Context().Value("id")
// 		userID, ok := idFromCtx.(string)
// 		if !ok {
// 			log.Printf("[%s] %s - error: userID is invalid", r.Method, r.RequestURI)
// 			w.WriteHeader(http.StatusInternalServerError)
// 			return 
// 		}
// 		log.Printf("[%s] %s %s\n", userID, r.Method, r.RequestURI)
// 		next(w, r)
// 	}
// }

// func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		userID := r.Header.Get("X-ID")
// 		if userID == "" {
// 			log.Printf("[%s] %s - error: X-ID not provided\n", r.Method, r.RequestURI)
// 			w.WriteHeader(http.StatusUnauthorized)
// 			return 
// 		}
// 		ctx := context.WithValue(r.Context(), "id", userID)
// 		r = r.WithContext(ctx)

// 		next(w, r)
// 	}
// }

// func handleUsers(w http.ResponseWriter, r *http.Request) {
// 	switch r.Method {
// 	case http.MethodGet:
// 		getUsers(w, r)
// 	case http.MethodPost:
// 		addUser(w, r)
// 	default:
// 		w.WriteHeader(http.StatusNotImplemented)
// 	}
// }

// func getUsers(w http.ResponseWriter, r *http.Request) {
	
// 	resp, err := json.Marshal(users)
// 	if err != nil {
// 		w.WriteHeader(http.StatusInternalServerError)
// 		log.Fatal(err)
// 		return
// 	}
// 	w.Write(resp)
// }

// func addUser(w http.ResponseWriter, r *http.Request) {
// 	reqBytes, err := io.ReadAll(r.Body)
// 	if err != nil {
// 		w.WriteHeader(http.StatusInternalServerError)
// 		log.Fatal(err)
// 		return
// 	}
// 	var user User
// 	if err = json.Unmarshal(reqBytes, &user); err != nil {
// 		w.WriteHeader(http.StatusBadRequest)
// 		log.Fatal(err)
// 		return
// 	}
// 	users = append(users, user)
// }