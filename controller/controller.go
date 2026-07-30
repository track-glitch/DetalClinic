package controller

import (
	"DentalClinic/model"
	"database/sql"
	"html/template"
	"net/http"
	"strconv"
)

func RenderRegisterPage(w http.ResponseWriter) {
	renderRegister(w, "")
}

// Handler รับค่า form และเรียก model
func RegisterSubmit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")
		name := r.FormValue("name")
		gender := r.FormValue("gender")
		dob := r.FormValue("dob")
		contact := r.FormValue("contact_number")
		address := r.FormValue("address")

		// ตรวจสอบ username ผ่าน model
		exists, err := model.CheckUserExists(db, username)
		if err != nil {
			renderRegister(w, "Database error: "+err.Error())
			return
		}
		if exists {
			renderRegister(w, "Username already exists")
			return
		}

		// Insert user
		userID, err := model.InsertUser(db, username, password)
		if err != nil {
			renderRegister(w, "Error inserting user: "+err.Error())
			return
		}

		// Insert patient
		err = model.InsertPatient(db, userID, name, gender, dob, contact, address)
		if err != nil {
			renderRegister(w, "Error inserting patient: "+err.Error())
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

// ฟังก์ชันช่วย render หน้า register พร้อม error
func renderRegister(w http.ResponseWriter, msg string) {
	tmpl, _ := template.ParseFiles("views/register.html")
	data := map[string]string{
		"Error": msg,
	}
	tmpl.Execute(w, data)
}

func LoginSubmit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		username := r.FormValue("username")
		password := r.FormValue("password")

		userID, role, err := model.CheckUserCredentials(db, username, password)
		if err != nil {
			tmpl := template.Must(template.ParseFiles("views/login.html"))
			tmpl.Execute(w, map[string]interface{}{
				"Error": err.Error(),
			})
			return
		}

		
		cookie := &http.Cookie{
			Name:  "user_id",
			Value: strconv.Itoa(userID),
			Path:  "/",
		}
		http.SetCookie(w, cookie)

		cookieRole := &http.Cookie{
			Name:  "role",
			Value: role,
			Path:  "/",
		}
		http.SetCookie(w, cookieRole)

		// Login ผ่าน -> Redirect ไปหน้า home
		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}
}

func HomePage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ตรวจสอบ cookie หรือ session ว่าผู้ใช้ login หรือยัง
		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// ดึงข้อมูลผู้ใช้จาก DB (optional)
		userIDStr := cookie.Value
		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			http.Error(w, "Invalid user ID", http.StatusBadRequest)
			return
		}

		var username string
		err = db.QueryRow("SELECT username FROM Users WHERE user_id = ?", userID).Scan(&username)
		if err != nil {
			http.Error(w, "User not found", http.StatusInternalServerError)
			return
		}

		// Fetch next appointment
		appointment, err := model.GetNextAppointment(db, userID)
		if err != nil {
			// Log the error but don't block the page from rendering
			// The template is designed to handle a nil appointment
			// For example: log.Printf("Error fetching appointment for user %d: %v", userID, err)
		}

		// Render หน้า home
		tmpl := template.Must(template.ParseFiles("views/Home.html"))
		data := map[string]interface{}{
			"Username":    username,
			"Appointment": appointment,
		}
		tmpl.Execute(w, data)
	}
}

func BookPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, _ := strconv.Atoi(cookie.Value)
		var username string
		db.QueryRow("SELECT username FROM Users WHERE user_id = ?", userID).Scan(&username)

		services, err := model.GetServices(db)
		if err != nil {
			http.Error(w, "Could not fetch services", http.StatusInternalServerError)
			return
		}

		doctors, err := model.GetDoctors(db)
		if err != nil {
			http.Error(w, "Could not fetch doctors", http.StatusInternalServerError)
			return
		}

		tmpl := template.Must(template.ParseFiles("views/Book.html"))
		data := map[string]interface{}{
			"Username": username,
			"Services": services,
			"Doctors":  doctors,
		}
		tmpl.Execute(w, data)
	}
}

func BookSubmit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, _ := strconv.Atoi(cookie.Value)

		patientID, err := model.GetPatientIDByUserID(db, userID)
		if err != nil {
			http.Error(w, "Patient not found", http.StatusInternalServerError)
			return
		}

		serviceID, _ := strconv.Atoi(r.FormValue("service_id"))
		doctorID, _ := strconv.Atoi(r.FormValue("doctor_id"))
		apptDate := r.FormValue("appointment_date")
		apptTime := r.FormValue("appointment_time")

		err = model.CreateAppointment(db, patientID, doctorID, serviceID, apptDate, apptTime)
		if err != nil {
			http.Error(w, "Failed to create appointment: "+err.Error(), http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/home", http.StatusSeeOther)
	}
}

func AppointmentsPage(db *sql.DB, successMsg, errorMsg string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, _ := strconv.Atoi(cookie.Value)

		searchQuery := r.URL.Query().Get("q")

		var username string
		db.QueryRow("SELECT username FROM Users WHERE user_id = ?", userID).Scan(&username)

		appointments, err := model.GetAppointments(db, userID, searchQuery)
		if err != nil {
			http.Error(w, "Could not fetch appointments", http.StatusInternalServerError)
			return
		}

		tmpl := template.Must(template.ParseFiles("views/Appointments.html"))
		data := map[string]interface{}{
			"Username":       username,
			"Appointments":   appointments,
			"SuccessMessage": successMsg,
			"ErrorMessage":   errorMsg,
			"SearchQuery":    searchQuery,
		}
		tmpl.Execute(w, data)
	}
}

func ProfilePage(db *sql.DB, successMsg, errorMsg string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, _ := strconv.Atoi(cookie.Value)

		username := ""
		db.QueryRow("SELECT username FROM Users WHERE user_id = ?", userID).Scan(&username)

		patient, err := model.GetPatientDetails(db, userID)
		if err != nil {
			http.Error(w, "Could not fetch patient details", http.StatusInternalServerError)
			return
		}

		tmpl := template.Must(template.ParseFiles("views/Profile.html"))
		data := map[string]interface{}{
			"Username":       username,
			"Patient":        patient,
			"SuccessMessage": successMsg,
			"ErrorMessage":   errorMsg,
		}
		tmpl.Execute(w, data)
	}
}

func ProfileSubmit(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, _ := strconv.Atoi(cookie.Value)

		name := r.FormValue("name")
		gender := r.FormValue("gender")
		dob := r.FormValue("dob")
		contact := r.FormValue("contact_number")
		address := r.FormValue("address")

		err = model.UpdatePatient(db, userID, name, gender, dob, contact, address)
		if err != nil {
			// Render the page again with an error message
			ProfilePage(db, "", "เกิดข้อผิดพลาดในการอัปเดตข้อมูล")(w, r)
			return
		}

		// Render the page again with a success message
		ProfilePage(db, "บันทึกข้อมูลเรียบร้อยแล้ว", "")(w, r)
	}
}

func HistoryPage(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, _ := strconv.Atoi(cookie.Value)

		username := ""
		db.QueryRow("SELECT username FROM Users WHERE user_id = ?", userID).Scan(&username)

		history, err := model.GetHistory(db, userID)
		if err != nil {
			http.Error(w, "Could not fetch history", http.StatusInternalServerError)
			return
		}

		tmpl := template.Must(template.ParseFiles("views/History.html"))
		data := map[string]interface{}{
			"Username": username,
			"History":  history,
		}
		tmpl.Execute(w, data)
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	// Expire the user_id cookie
	cookieUserID := &http.Cookie{
		Name:   "user_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // Expires immediately
	}
	http.SetCookie(w, cookieUserID)

	// Expire the role cookie
	cookieRole := &http.Cookie{
		Name:   "role",
		Value:  "",
		Path:   "/",
		MaxAge: -1, // Expires immediately
	}
	http.SetCookie(w, cookieRole)

	// Redirect to the login page
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func CancelAppointmentHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		cookie, err := r.Cookie("user_id")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		userID, _ := strconv.Atoi(cookie.Value)

		appointmentIDStr := r.FormValue("appointment_id")
		appointmentID, err := strconv.Atoi(appointmentIDStr)
		if err != nil {
			http.Error(w, "Invalid appointment ID", http.StatusBadRequest)
			return
		}

		err = model.CancelAppointment(db, appointmentID, userID)
		if err != nil {
			AppointmentsPage(db, "", "เกิดข้อผิดพลาด: "+err.Error())(w, r)
			return
		}

		AppointmentsPage(db, "ยกเลิกนัดหมายเรียบร้อยแล้ว", "")(w, r)
	}
}
