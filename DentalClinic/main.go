package main

import (
	"DentalClinic/controller"
	"database/sql"
	"fmt"
	"html/template"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func showLogin(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("views/Login.html"))
	tmpl.Execute(w, nil)
}

func main() {

	db, err := sql.Open("mysql", "root:1234@tcp(127.0.0.1:3306)/goproject")
	if err != nil {
		panic(err.Error())
	}
	defer db.Close()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Routes
	http.HandleFunc("/login", showLogin)
	http.HandleFunc("/login/submit", controller.LoginSubmit(db))
	http.HandleFunc("/register", func(w http.ResponseWriter, r *http.Request) {
		controller.RenderRegisterPage(w)
	})
	http.HandleFunc("/register/submit", controller.RegisterSubmit(db))
	http.HandleFunc("/home", controller.HomePage(db))
	http.HandleFunc("/book", controller.BookPage(db))
	http.HandleFunc("/book/submit", controller.BookSubmit(db))
	http.HandleFunc("/appointments", controller.AppointmentsPage(db, "", ""))
	http.HandleFunc("/profile", controller.ProfilePage(db, "", ""))
	http.HandleFunc("/profile/submit", controller.ProfileSubmit(db))
	http.HandleFunc("/history", controller.HistoryPage(db))
	http.HandleFunc("/logout", controller.Logout)
	http.HandleFunc("/appointment/cancel", controller.CancelAppointmentHandler(db))

	fmt.Println("Server running on http://localhost:8090")
	http.ListenAndServe(":8090", nil)

}
