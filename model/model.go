package model

import (
	"database/sql"
	"errors"
)

type User struct {
	UserID   int
	Username string
	Password string
	Role     string
}

type Patient struct {
	PatientID     int
	UserID        int
	Name          string
	Gender        string
	Dob           string
	ContactNumber string
	Address       string
	DobForInput   string // Field for HTML date input format
}

type HistoryItem struct {
	AppointmentDate string
	DoctorName      string
	ServiceName     string
	Status          string
	Notes           string
}

type Service struct {
	ServiceID   int
	ServiceName string
	Price       string // Use string for template display
}

type Doctor struct {
	DoctorID       int
	Name           string
	Specialization string
}

type Appointment struct {
	AppointmentID   int
	PatientID       int
	DoctorID        int
	ServiceID       int
	AppointmentDate string
	AppointmentTime string
	Status          string
	ServiceName     string // Added field
	DoctorName      string // Added field
	Date            string // For GetNextAppointment
	Time            string // For GetNextAppointment
	Dentist         string // For GetNextAppointment
}

func GetNextAppointment(db *sql.DB, userID int) (*Appointment, error) {
	var app Appointment
	query := `
        SELECT 
            DATE_FORMAT(a.appointment_date, '%d %M %Y'), 
            TIME_FORMAT(a.appointment_time, '%H:%i น.'), 
            d.name,
            a.status
        FROM Appointments a
        JOIN Patients p ON a.patient_id = p.patient_id
        JOIN Doctors d ON a.doctor_id = d.doctor_id
        WHERE p.user_id = ? AND a.appointment_date >= CURDATE()
        ORDER BY a.appointment_date, a.appointment_time
        LIMIT 1`

	err := db.QueryRow(query, userID).Scan(
		&app.Date,
		&app.Time,
		&app.Dentist,
		&app.Status,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No upcoming appointment is not an error
		}
		return nil, err
	}
	return &app, nil
}

func GetAppointments(db *sql.DB, userID int, searchQuery string) ([]Appointment, error) {
	patientID, err := GetPatientIDByUserID(db, userID)
	if err != nil {
		return nil, err
	}

	baseQuery := `
		SELECT 
			a.appointment_id,
			DATE_FORMAT(a.appointment_date, '%d-%m-%Y'), 
			TIME_FORMAT(a.appointment_time, '%H:%i'), 
			s.service_name, 
			d.name, 
			a.status
		FROM Appointments a
		JOIN Appointment_Services AS app_s ON a.appointment_id = app_s.appointment_id
		JOIN Services s ON app_s.service_id = s.service_id
		JOIN Doctors d ON a.doctor_id = d.doctor_id
		WHERE a.patient_id = ? AND a.status = 'Scheduled'`

	args := []interface{}{patientID}

	if searchQuery != "" {
		baseQuery += " AND (d.name LIKE ? OR s.service_name LIKE ?)"
		searchPattern := "%" + searchQuery + "%"
		args = append(args, searchPattern, searchPattern)
	}

	baseQuery += " ORDER BY a.appointment_date DESC, a.appointment_time DESC"

	rows, err := db.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var appointments []Appointment
	for rows.Next() {
		var app Appointment
		if err := rows.Scan(&app.AppointmentID, &app.AppointmentDate, &app.AppointmentTime, &app.ServiceName, &app.DoctorName, &app.Status); err != nil {
			return nil, err
		}
		appointments = append(appointments, app)
	}
	return appointments, nil
}

func GetPatientDetails(db *sql.DB, userID int) (*Patient, error) {
	var p Patient
	query := "SELECT name, gender, dob, contact_number, address FROM Patients WHERE user_id = ?"
	err := db.QueryRow(query, userID).Scan(&p.Name, &p.Gender, &p.Dob, &p.ContactNumber, &p.Address)
	if err != nil {
		return nil, err
	}
	// Format date for HTML input
	p.DobForInput = p.Dob[0:10] // Assumes DOB is in 'YYYY-MM-DD HH:MM:SS' format
	return &p, nil
}

func UpdatePatient(db *sql.DB, userID int, name, gender, dob, contact, address string) error {
	query := `
		UPDATE Patients 
		SET name = ?, gender = ?, dob = ?, contact_number = ?, address = ?
		WHERE user_id = ?`
	_, err := db.Exec(query, name, gender, dob, contact, address, userID)
	return err
}

func GetHistory(db *sql.DB, userID int) ([]HistoryItem, error) {
	patientID, err := GetPatientIDByUserID(db, userID)
	if err != nil {
		return nil, err
	}

	query := `
		SELECT 
			DATE_FORMAT(a.appointment_date, '%d %M %Y'),
			d.name,
			s.service_name,
			a.status,
			COALESCE(mr.notes, 'ไม่มีบันทึก')
		FROM Appointments a
		JOIN Doctors d ON a.doctor_id = d.doctor_id
		JOIN Appointment_Services asv ON a.appointment_id = asv.appointment_id
		JOIN Services s ON asv.service_id = s.service_id
		LEFT JOIN MedicalRecords mr ON a.appointment_id = mr.appointment_id
		WHERE a.patient_id = ? AND a.status IN ('Completed', 'Cancelled')
		ORDER BY a.appointment_date DESC, a.appointment_time DESC
	`
	rows, err := db.Query(query, patientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var history []HistoryItem
	for rows.Next() {
		var item HistoryItem
		if err := rows.Scan(&item.AppointmentDate, &item.DoctorName, &item.ServiceName, &item.Status, &item.Notes); err != nil {
			return nil, err
		}
		history = append(history, item)
	}
	return history, nil
}

func CancelAppointment(db *sql.DB, appointmentID int, userID int) error {
	// First, verify the appointment belongs to the user to prevent unauthorized cancellations.
	var patientID int
	err := db.QueryRow("SELECT patient_id FROM Patients WHERE user_id = ?", userID).Scan(&patientID)
	if err != nil {
		return errors.New("user not found")
	}

	// Now, update the appointment status
	query := "UPDATE Appointments SET status = 'Cancelled' WHERE appointment_id = ? AND patient_id = ?"
	res, err := db.Exec(query, appointmentID, patientID)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("no appointment found to cancel or permission denied")
	}

	return nil
}

func GetServices(db *sql.DB) ([]Service, error) {
	rows, err := db.Query("SELECT service_id, service_name, FORMAT(price, 2) FROM Services ORDER BY service_name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var s Service
		if err := rows.Scan(&s.ServiceID, &s.ServiceName, &s.Price); err != nil {
			return nil, err
		}
		services = append(services, s)
	}
	return services, nil
}

func GetDoctors(db *sql.DB) ([]Doctor, error) {
	rows, err := db.Query("SELECT doctor_id, name, specialization FROM Doctors ORDER BY name")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var doctors []Doctor
	for rows.Next() {
		var d Doctor
		if err := rows.Scan(&d.DoctorID, &d.Name, &d.Specialization); err != nil {
			return nil, err
		}
		doctors = append(doctors, d)
	}
	return doctors, nil
}

func GetPatientIDByUserID(db *sql.DB, userID int) (int, error) {
	var patientID int
	err := db.QueryRow("SELECT patient_id FROM Patients WHERE user_id = ?", userID).Scan(&patientID)
	if err != nil {
		return 0, err
	}
	return patientID, nil
}

func CreateAppointment(db *sql.DB, patientID, doctorID, serviceID int, apptDate, apptTime string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}

	// Insert into Appointments
	res, err := tx.Exec(
		"INSERT INTO Appointments (patient_id, doctor_id, appointment_date, appointment_time, status) VALUES (?, ?, ?, ?, 'Scheduled')",
		patientID, doctorID, apptDate, apptTime,
	)
	if err != nil {
		tx.Rollback()
		return err
	}
	appointmentID, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		return err
	}

	// Insert into Appointment_Services
	_, err = tx.Exec(
		"INSERT INTO Appointment_Services (appointment_id, service_id) VALUES (?, ?)",
		appointmentID, serviceID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

func CheckUserCredentials(db *sql.DB, username, password string) (int, string, error) {
	var userID int
	var role string
	var dbPassword string

	err := db.QueryRow("SELECT user_id, password, role FROM Users WHERE username = ?", username).
		Scan(&userID, &dbPassword, &role)
	if err != nil {
		if err == sql.ErrNoRows {
			return 0, "", errors.New("username not found")
		}
		return 0, "", err
	}

	if dbPassword != password {
		return 0, "", errors.New("incorrect password")
	}

	return userID, role, nil
}

func InsertUser(db *sql.DB, username, password string) (int64, error) {
	res, err := db.Exec("INSERT INTO Users (username, password, role) VALUES (?, ?, 'Patient')", username, password)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return id, nil
}

// CheckUserExists ตรวจสอบว่ามี username นี้แล้วหรือยัง
func CheckUserExists(db *sql.DB, username string) (bool, error) {
	var existing string
	err := db.QueryRow("SELECT username FROM Users WHERE username = ?", username).Scan(&existing)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// InsertPatient เพิ่มข้อมูลผู้ป่วยลง DB
func InsertPatient(db *sql.DB, userID int64, name, gender, dob, contact, address string) error {
	_, err := db.Exec(
		"INSERT INTO Patients (user_id, name, gender, dob, contact_number, address, medical_history) VALUES (?, ?, ?, ?, ?, ?, ?)",
		userID, name, gender, dob, contact, address, "No history",
	)
	return err
}
