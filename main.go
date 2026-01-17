package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Mock data structures
type Response struct {
	Response        string `json:"response"`
	AdditionalData  string `json:"additionalData"`
	CodeError       string `json:"codeError,omitempty"`
	Photo           string `json:"photo,omitempty"`
	Nom             string `json:"nom,omitempty"`
	Prenom          string `json:"prenom,omitempty"`
	LastConnection  string `json:"lastconnection,omitempty"`
	IdPorteur       string `json:"idPorteur,omitempty"`
	Tel             string `json:"tel,omitempty"`
	Email           string `json:"mail,omitempty"`
	Id              string `json:"id,omitempty"`
	EtatCarte       string `json:"etatCarte,omitempty"`
	Rib             string `json:"rib,omitempty"`
	NumCarte        string `json:"numCarte,omitempty"`
	Niveau          string `json:"niveau,omitempty"`
	DateExpiration  string `json:"dateExpiration,omitempty"`
	CodeAgence      string `json:"CodeAgence,omitempty"`
	DateDebut       string `json:"dateDebut,omitempty"`
	IsPack          string `json:"isPack,omitempty"`
}

type BeneficiaryResponse struct {
	ListeBeneficiaire string `json:"listeBeneficiaire"`
	AdditionalData    string `json:"additionalData"`
}

type AccountCheckResponse struct {
	Response          string `json:"response"`
	AdditionalData    string `json:"additionalData"`
	Nom               string `json:"nom,omitempty"`
	Prenom            string `json:"prenom,omitempty"`
	PieceIdentite     string `json:"pieceldentite,omitempty"`
	Passport          string `json:"passport,omitempty"`
	Adresse           string `json:"adresse,omitempty"`
	Tel               string `json:"tel,omitempty"`
	Profession        string `json:"Profession,omitempty"`
	NumeroCompte      string `json:"numerocompte,omitempty"`
	CodeClient        string `json:"codeclient,omitempty"`
	DateFin           string `json:"datefin,omitempty"`
	Solde             string `json:"solde,omitempty"`
	Email             string `json:"mail,omitempty"`
	NumCarte          string `json:"numCarte,omitempty"`
	NumSerieCarte     string `json:"numSerieCarte,omitempty"`
	LastDebit         string `json:"lastDebit,omitempty"`
	LastCredit        string `json:"lastCredit,omitempty"`
	Niveau            string `json:"niveau,omitempty"`
}

type TransferPageResponse struct {
	AdditionalData    string `json:"AdditionalData"`
	Response          string `json:"Response"`
	ProfilPeriodeLibelle string `json:"profilperiodeLibelle"`
	DateReference     string `json:"dateReference"`
	MntMinRech        string `json:"mntMinRech"`
	MntMaxRech        string `json:"mntMaxRech"`
	NbrRechRest       string `json:"nbrRechRest"`
	ListeBeneficiaire string `json:"listeBeneficiaire"`
}

type OTPSendResponse struct {
	Response         string `json:"Reponse"`
	AdditionalData   string `json:"additionalData"`
	Otp              string `json:"otp"`
}

type TransactionHistoryResponse struct {
	Response          string `json:"response"`
	AdditionalData    string `json:"additionalData"`
	ListeTransaction  string `json:"listeTransaction,omitempty"`
}

type ClientInfoResponse struct {
	Response          string `json:"response"`
	AdditionalData    string `json:"additionalData"`
	Solde             string `json:"solde,omitempty"`
	ListeTransactions string `json:"listeTransactions,omitempty"`
	EtatCarte         string `json:"etatCarte,omitempty"`
	NbrNotif          string `json:"nbrNotif,omitempty"`
	LastConnection    string `json:"lastconnection,omitempty"`
	IdPorteur         string `json:"idPorteur,omitempty"`
	Tel               string `json:"tel,omitempty"`
	Email             string `json:"mail,omitempty"`
	Id                string `json:"id,omitempty"`
	Rib               string `json:"rib,omitempty"`
}

type TransferOperationResponse struct {
	Response        string `json:"Response"`
	AdditionalData  string `json:"additionalData"`
	Frais           string `json:"Frais"`
}

func main() {
	// Register handlers for all endpoints
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XX09", versionCheckHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA02V3", authenticationHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA08V3", verifyAuthenticationHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XX07", getBeneficiariesHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XC01V2", checkAccountByPhoneHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XC11", modifyProfileHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA09V2", verifyOTPHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XTH03V3", getClientInfoHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XTH00", historyHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA01", logoutHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA00", changePasswordHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XC12V2", checkClientByIdHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA05V5", sendOTPVerificationHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XC08V2", moneyTransferPageHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/NL001", notificationsListHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XA05V2", generateOTPHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XTH03V2", getCardInfoFromLoginHandler)
	http.HandleFunc("/mxplus/services/applicationMobileServiceV3/XPCK02", transferOperationHandler)
	
	// Add a default handler for testing
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "GoCash Mobile API Simulator is running!\nAvailable endpoints:\n")
		fmt.Fprintf(w, "- /mxplus/services/applicationMobileServiceV3/XX09 (Version Check)\n")
		fmt.Fprintf(w, "- /mxplus/services/applicationMobileServiceV3/XA02V3 (Authentication)\n")
		fmt.Fprintf(w, "- /mxplus/services/applicationMobileServiceV3/XA08V3 (Verify Authentication)\n")
		fmt.Fprintf(w, "- /mxplus/services/applicationMobileServiceV3/XX07 (Get Beneficiaries)\n")
		fmt.Fprintf(w, "- And many more... (see code for full list)\n")
	})

	port := ":13132"
	log.Printf("GoCash Mobile API Simulator starting on port %s", port)
	log.Printf("Access the API at http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}

// Helper function to send JSON response
func sendJSONResponse(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

// 2.1. Verification de la version
func versionCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Version is up to date",
	}
	
	sendJSONResponse(w, response)
}

// 2.2. Authentification
func authenticationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Authentication successful",
		CodeError:      "",
		Photo:          "https://example.com/profile.jpg",
		Nom:            "BENNOUJ",
		Prenom:         "Mohamed",
		LastConnection: time.Now().Add(-2*time.Hour).Format("2006-01-02 15:04:05"),
		IdPorteur:      "POR123456",
		Tel:            "+212612345678",
		Email:          "mohamed.bennouj@example.com",
		Id:             "CLIENT789",
		EtatCarte:      "ACTIVE",
		Rib:            "123456789012345678901234",
		NumCarte:       "1234 5678 9012 3456",
		Niveau:         "GOLD",
		DateExpiration: "2027-12-31",
		CodeAgence:     "AG001",
	}
	
	sendJSONResponse(w, response)
}

// 2.3. Verifier Authentification
func verifyAuthenticationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Authentication verified",
		CodeError:      "",
		Photo:          "https://example.com/profile.jpg",
		Nom:            "BENNOUJ",
		Prenom:         "Mohamed",
		LastConnection: time.Now().Add(-1*time.Hour).Format("2006-01-02 15:04:05"),
		IdPorteur:      "POR123456",
		Tel:            "+212612345678",
		Email:          "mohamed.bennouj@example.com",
		Id:             "CLIENT789",
		EtatCarte:      "ACTIVE",
		Rib:            "123456789012345678901234",
		NumCarte:       "1234 5678 9012 3456",
		Niveau:         "GOLD",
		DateExpiration: "2027-12-31",
		CodeAgence:     "AG001",
		DateDebut:      "2023-01-15",
		IsPack:         "PREMIUM",
	}
	
	sendJSONResponse(w, response)
}

// 2.4. Get Liste Beneficiaires
func getBeneficiariesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock beneficiaries list (in real scenario, this would be JSON)
	beneficiaries := `[
		{"id": "BEN001", "nom": "ATIFI", "prenom": "Kamal", "tel": "+212622334455", "type": "FAMILY"},
		{"id": "BEN002", "nom": "ALAOUI", "prenom": "Fatima", "tel": "+212633445566", "type": "FRIEND"},
		{"id": "BEN003", "nom": "COMPANY", "prenom": "XYZ Corp", "tel": "+212644556677", "type": "BUSINESS"}
	]`
	
	response := BeneficiaryResponse{
		ListeBeneficiaire: beneficiaries,
		AdditionalData:    "3 beneficiaries found",
	}
	
	sendJSONResponse(w, response)
}

// 2.5. Check compte par numero du telephone
func checkAccountByPhoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := AccountCheckResponse{
		Response:       "success",
		AdditionalData: "Account found and active",
		Nom:            "ATIFI",
		Prenom:         "Kamal",
		PieceIdentite:  "CIN123456",
		Passport:       "P7890123",
		Adresse:        "123 Rue Mohammed V, Casablanca",
		Tel:            "+212622334455",
		Profession:     "Engineer",
		NumeroCompte:   "0987654321",
		CodeClient:     "CLIENT456",
		DateFin:        "2028-06-30",
		Solde:          "15000.50",
		Email:          "kamal.atifi@example.com",
		NumCarte:       "9876 5432 1098 7654",
		NumSerieCarte:  "SER789012",
		LastDebit:      "2025-09-14 10:30:00",
		LastCredit:     "2025-09-13 15:45:00",
		Niveau:         "SILVER",
	}
	
	sendJSONResponse(w, response)
}

// 2.6. Modification informations profil
func modifyProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Profile updated successfully",
	}
	
	sendJSONResponse(w, response)
}

// 2.7. Ajouter bénéficiaire (simplified response)
func addBeneficiaryHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Beneficiary added successfully",
	}
	
	sendJSONResponse(w, response)
}

// 2.8. Verifier OTP
func verifyOTPHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "OTP verified",
		CodeError:      "",
		Photo:          "https://example.com/profile.jpg",
	}
	
	sendJSONResponse(w, response)
}

// 2.9. Recuperer les informations du client
func getClientInfoHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock transactions list
	transactions := `[
		{"date": "2025-09-14", "type": "DEBIT", "amount": "500.00", "description": "Shopping"},
		{"date": "2025-09-13", "type": "CREDIT", "amount": "2000.00", "description": "Salary"},
		{"date": "2025-09-12", "type": "DEBIT", "amount": "100.00", "description": "Coffee"}
	]`
	
	response := ClientInfoResponse{
		Response:          "success",
		AdditionalData:    "Client information retrieved",
		Solde:             "12500.75",
		ListeTransactions: transactions,
		EtatCarte:         "ACTIVE",
		NbrNotif:          "3",
		LastConnection:    time.Now().Add(-30*time.Minute).Format("2006-01-02 15:04:05"),
		IdPorteur:         "POR123456",
		Tel:               "+212612345678",
		Email:             "mohamed.bennouj@example.com",
		Id:                "CLIENT789",
		Rib:               "123456789012345678901234",
	}
	
	sendJSONResponse(w, response)
}

// 2.10. Historique
func historyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock transaction history
	transactions := `[
		{"id": "TXN001", "date": "2025-09-14 14:30:00", "type": "TRANSFER", "amount": "1000.00", "beneficiary": "Kamal ATIFI", "status": "COMPLETED"},
		{"id": "TXN002", "date": "2025-09-13 09:15:00", "type": "DEPOSIT", "amount": "5000.00", "description": "Bank deposit", "status": "COMPLETED"},
		{"id": "TXN003", "date": "2025-09-12 16:45:00", "type": "PAYMENT", "amount": "250.00", "merchant": "Supermarket", "status": "COMPLETED"}
	]`
	
	response := TransactionHistoryResponse{
		Response:         "success",
		AdditionalData:   "Transaction history retrieved",
		ListeTransaction: transactions,
	}
	
	sendJSONResponse(w, response)
}

// 2.11. Deconnexion
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Logged out successfully",
	}
	
	sendJSONResponse(w, response)
}

// 2.12. Modifier mot de passe
func changePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Password changed successfully",
	}
	
	sendJSONResponse(w, response)
}

// 2.13. Check client par son id
func checkClientByIdHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := Response{
		Response:       "success",
		AdditionalData: "Client found",
		Tel:            "+212612345678",
	}
	
	sendJSONResponse(w, response)
}

// 2.14. Send otp verification
func sendOTPVerificationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := OTPSendResponse{
		Response:       "success",
		AdditionalData: "OTP sent successfully",
		Otp:            "123456",
	}
	
	sendJSONResponse(w, response)
}

// 2.15. Page transfert d'argent
func moneyTransferPageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock beneficiaries for transfer page
	beneficiaries := `[
		{"id": "BEN001", "nom": "ATIFI", "prenom": "Kamal", "tel": "+212622334455"},
		{"id": "BEN002", "nom": "ALAOUI", "prenom": "Fatima", "tel": "+212633445566"}
	]`
	
	response := TransferPageResponse{
		AdditionalData:        "Transfer page data loaded",
		Response:              "success",
		ProfilPeriodeLibelle: "Monthly transfer limit",
		DateReference:         time.Now().Format("2006-01-02"),
		MntMinRech:            "10.00",
		MntMaxRech:            "5000.00",
		NbrRechRest:           "15",
		ListeBeneficiaire:     beneficiaries,
	}
	
	sendJSONResponse(w, response)
}

// 2.16. Liste notifications
func notificationsListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock notifications list
	notifications := `[
		{"id": "NOT001", "title": "Welcome", "message": "Welcome to GoCash", "date": "2025-09-10", "read": true},
		{"id": "NOT002", "title": "Transaction", "message": "Transfer of 1000 MAD completed", "date": "2025-09-14", "read": false},
		{"id": "NOT003", "title": "Security", "message": "New login detected", "date": "2025-09-13", "read": false}
	]`
	
	response := Response{
		Response:       "success",
		AdditionalData: notifications,
	}
	
	sendJSONResponse(w, response)
}

// 2.17. Generer OTP
func generateOTPHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := OTPSendResponse{
		Response:       "success",
		AdditionalData: "OTP generated successfully",
		Otp:            "654321",
	}
	
	sendJSONResponse(w, response)
}

// 2.18. Get info card from login
func getCardInfoFromLoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock transactions
	transactions := `[
		{"date": "2025-09-14", "amount": "-1000.00", "description": "Transfer to K. ATIFI"},
		{"date": "2025-09-13", "amount": "+5000.00", "description": "Salary deposit"}
	]`
	
	response := ClientInfoResponse{
		Response:          "success",
		AdditionalData:    "Card information retrieved",
		Solde:             "12500.75",
		ListeTransactions: transactions, // Fixed: Changed from ListeTransaction to ListeTransactions
		EtatCarte:         "ACTIVE",
		NbrNotif:          "2",
	}
	
	sendJSONResponse(w, response)
}

// 2.19. Operation de transfert
func transferOperationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}
	
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	response := TransferOperationResponse{
		Response:       "success",
		AdditionalData: "Transfer completed successfully. Reference: TXN987654",
		Frais:          "5.00",
	}
	
	sendJSONResponse(w, response)
}
