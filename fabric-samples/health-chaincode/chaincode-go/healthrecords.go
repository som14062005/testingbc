package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// SmartContract provides functions for managing healthcare records
type SmartContract struct {
	contractapi.Contract
}

// PatientRecord represents a patient's medical record
type PatientRecord struct {
	ID          string    `json:"id"`
	PatientName string    `json:"patientName"`
	Age         int       `json:"age"`
	BloodType   string    `json:"bloodType"`
	Allergies   []string  `json:"allergies"`
	Medications []string  `json:"medications"`
	Visits      []Visit   `json:"visits"`
	CreatedBy   string    `json:"createdBy"`
	LastUpdated time.Time `json:"lastUpdated"`
	UpdatedBy   string    `json:"updatedBy"`
	DocType     string    `json:"docType"`
}

// Visit represents a medical visit
type Visit struct {
	Date      string `json:"date"`
	Doctor    string `json:"doctor"`
	Diagnosis string `json:"diagnosis"`
	Treatment string `json:"treatment"`
	Notes     string `json:"notes"`
}

// User represents system users (doctors/patients)
type User struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Role    string `json:"role"` // "doctor" or "patient"
	OrgMSP  string `json:"orgMSP"`
	DocType string `json:"docType"`
}

// InitLedger adds a base set of records to the ledger
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	// Create sample users
	users := []User{
		{ID: "DOC001", Name: "Dr. Smith", Role: "doctor", OrgMSP: "Org1MSP", DocType: "user"},
		{ID: "DOC002", Name: "Dr. Johnson", Role: "doctor", OrgMSP: "Org2MSP", DocType: "user"},
		{ID: "P001", Name: "John Doe", Role: "patient", OrgMSP: "Org1MSP", DocType: "user"},
		{ID: "P002", Name: "Jane Smith", Role: "patient", OrgMSP: "Org2MSP", DocType: "user"},
	}

	for _, user := range users {
		userJSON, err := json.Marshal(user)
		if err != nil {
			return err
		}
		err = ctx.GetStub().PutState(user.ID, userJSON)
		if err != nil {
			return fmt.Errorf("failed to put user %s to world state: %v", user.ID, err)
		}
	}

	// Create sample patient records
	records := []PatientRecord{
		{
			ID:          "P001",
			PatientName: "John Doe",
			Age:         35,
			BloodType:   "O+",
			Allergies:   []string{"Penicillin", "Peanuts"},
			Medications: []string{"Lisinopril 10mg"},
			Visits: []Visit{
				{
					Date:      "2024-09-10",
					Doctor:    "Dr. Smith",
					Diagnosis: "Hypertension",
					Treatment: "Prescribed Lisinopril",
					Notes:     "Patient responding well to treatment",
				},
			},
			CreatedBy:   "DOC001",
			LastUpdated: time.Now(),
			UpdatedBy:   "DOC001",
			DocType:     "patientRecord",
		},
		{
			ID:          "P002",
			PatientName: "Jane Smith",
			Age:         28,
			BloodType:   "A-",
			Allergies:   []string{"Shellfish"},
			Medications: []string{"Birth Control"},
			Visits: []Visit{
				{
					Date:      "2024-09-05",
					Doctor:    "Dr. Wilson",
					Diagnosis: "Annual Checkup",
					Treatment: "No treatment needed",
					Notes:     "All vitals normal",
				},
			},
			CreatedBy:   "DOC002",
			LastUpdated: time.Now(),
			UpdatedBy:   "DOC002",
			DocType:     "patientRecord",
		},
	}

	for _, record := range records {
		recordJSON, err := json.Marshal(record)
		if err != nil {
			return err
		}
		err = ctx.GetStub().PutState("RECORD_"+record.ID, recordJSON)
		if err != nil {
			return fmt.Errorf("failed to put record %s to world state: %v", record.ID, err)
		}
	}

	return nil
}

// CreatePatientRecord creates a new patient record
func (s *SmartContract) CreatePatientRecord(ctx contractapi.TransactionContextInterface, recordID, patientName string, age int, bloodType string) error {
	// Check if caller is a doctor
	callerID, err := s.getCallerID(ctx)
	if err != nil {
		return err
	}

	caller, err := s.GetUser(ctx, callerID)
	if err != nil {
		return fmt.Errorf("caller not found: %v", err)
	}

	if caller.Role != "doctor" {
		return fmt.Errorf("access denied: only doctors can create patient records")
	}

	exists, err := s.PatientRecordExists(ctx, recordID)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("patient record %s already exists", recordID)
	}

	record := PatientRecord{
		ID:          recordID,
		PatientName: patientName,
		Age:         age,
		BloodType:   bloodType,
		Allergies:   []string{},
		Medications: []string{},
		Visits:      []Visit{},
		CreatedBy:   callerID,
		LastUpdated: time.Now(),
		UpdatedBy:   callerID,
		DocType:     "patientRecord",
	}

	recordJSON, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState("RECORD_"+recordID, recordJSON)
}

// ReadPatientRecord returns the patient record stored in the world state
func (s *SmartContract) ReadPatientRecord(ctx contractapi.TransactionContextInterface, recordID string) (*PatientRecord, error) {
	// Check access permissions
	callerID, err := s.getCallerID(ctx)
	if err != nil {
		return nil, err
	}

	caller, err := s.GetUser(ctx, callerID)
	if err != nil {
		return nil, fmt.Errorf("caller not found: %v", err)
	}

	// Doctors can access any record, patients only their own
	if caller.Role == "patient" && caller.ID != recordID {
		return nil, fmt.Errorf("access denied: patients can only view their own records")
	}

	recordJSON, err := ctx.GetStub().GetState("RECORD_" + recordID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if recordJSON == nil {
		return nil, fmt.Errorf("patient record %s does not exist", recordID)
	}

	var record PatientRecord
	err = json.Unmarshal(recordJSON, &record)
	if err != nil {
		return nil, err
	}

	return &record, nil
}

// UpdatePatientRecord updates an existing patient record
func (s *SmartContract) UpdatePatientRecord(ctx contractapi.TransactionContextInterface, recordID string, updatedRecord string) error {
	// Check if caller is a doctor
	callerID, err := s.getCallerID(ctx)
	if err != nil {
		return err
	}

	caller, err := s.GetUser(ctx, callerID)
	if err != nil {
		return fmt.Errorf("caller not found: %v", err)
	}

	if caller.Role != "doctor" {
		return fmt.Errorf("access denied: only doctors can update patient records")
	}

	exists, err := s.PatientRecordExists(ctx, recordID)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("patient record %s does not exist", recordID)
	}

	var record PatientRecord
	err = json.Unmarshal([]byte(updatedRecord), &record)
	if err != nil {
		return fmt.Errorf("invalid record format: %v", err)
	}

	// Ensure immutable fields are not changed
	record.ID = recordID
	record.LastUpdated = time.Now()
	record.UpdatedBy = callerID
	record.DocType = "patientRecord"

	recordJSON, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState("RECORD_"+recordID, recordJSON)
}

// AddVisit adds a new visit to a patient's record
func (s *SmartContract) AddVisit(ctx contractapi.TransactionContextInterface, recordID, date, diagnosis, treatment, notes string) error {
	// Check if caller is a doctor
	callerID, err := s.getCallerID(ctx)
	if err != nil {
		return err
	}

	caller, err := s.GetUser(ctx, callerID)
	if err != nil {
		return fmt.Errorf("caller not found: %v", err)
	}

	if caller.Role != "doctor" {
		return fmt.Errorf("access denied: only doctors can add visits")
	}

	record, err := s.ReadPatientRecord(ctx, recordID)
	if err != nil {
		return err
	}

	newVisit := Visit{
		Date:      date,
		Doctor:    caller.Name,
		Diagnosis: diagnosis,
		Treatment: treatment,
		Notes:     notes,
	}

	record.Visits = append(record.Visits, newVisit)
	record.LastUpdated = time.Now()
	record.UpdatedBy = callerID

	recordJSON, err := json.Marshal(record)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState("RECORD_"+recordID, recordJSON)
}

// PatientRecordExists returns true when record with given ID exists in world state
func (s *SmartContract) PatientRecordExists(ctx contractapi.TransactionContextInterface, recordID string) (bool, error) {
	recordJSON, err := ctx.GetStub().GetState("RECORD_" + recordID)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}

	return recordJSON != nil, nil
}

// GetUser returns a user from the world state
func (s *SmartContract) GetUser(ctx contractapi.TransactionContextInterface, userID string) (*User, error) {
	userJSON, err := ctx.GetStub().GetState(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to read from world state: %v", err)
	}
	if userJSON == nil {
		return nil, fmt.Errorf("user %s does not exist", userID)
	}

	var user User
	err = json.Unmarshal(userJSON, &user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// GetAllPatientRecords returns all patient records (doctors only)
func (s *SmartContract) GetAllPatientRecords(ctx contractapi.TransactionContextInterface) ([]*PatientRecord, error) {
	// Check if caller is a doctor
	callerID, err := s.getCallerID(ctx)
	if err != nil {
		return nil, err
	}

	caller, err := s.GetUser(ctx, callerID)
	if err != nil {
		return nil, fmt.Errorf("caller not found: %v", err)
	}

	if caller.Role != "doctor" {
		return nil, fmt.Errorf("access denied: only doctors can view all patient records")
	}

	resultsIterator, err := ctx.GetStub().GetStateByRange("RECORD_", "RECORD_~")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var records []*PatientRecord
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var record PatientRecord
		err = json.Unmarshal(queryResponse.Value, &record)
		if err != nil {
			return nil, err
		}
		records = append(records, &record)
	}

	return records, nil
}

// getCallerID gets the ID of the transaction caller
func (s *SmartContract) getCallerID(ctx contractapi.TransactionContextInterface) (string, error) {
	// In a real implementation, this would extract the caller's identity from the certificate
	// For demo purposes, we'll use a simplified approach
	clientIdentity := ctx.GetClientIdentity()
	callerID, err := clientIdentity.GetID()
	if err != nil {
		return "", fmt.Errorf("failed to get caller ID: %v", err)
	}

	// Extract just the user ID part (this is simplified)
	// In production, you'd properly parse the X.509 certificate
	return callerID, nil
}

func main() {
	healthcareChaincode, err := contractapi.NewChaincode(&SmartContract{})
	if err != nil {
		fmt.Printf("Error creating healthcare chaincode: %v", err)
		return
	}

	if err := healthcareChaincode.Start(); err != nil {
		fmt.Printf("Error starting healthcare chaincode: %v", err)
	}
}
