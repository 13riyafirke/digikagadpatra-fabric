package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

// ================= STRUCTS =================

type Holder struct {
	AadhaarHash string   `json:"aadhaarHash"`
	Name        string   `json:"name"`
	DOB         string   `json:"dob"`
	Certificates []string `json:"certificates"`
	Documents    []string `json:"documents"`
}

type Certificate struct {
	CertID      string   `json:"certId"`
	AadhaarHash string   `json:"aadhaarHash"`
	StudentName string   `json:"studentName"`
	FatherName  string   `json:"fatherName"`
	Course      string   `json:"course"`
	Branch      string   `json:"branch"`
	University  string   `json:"university"`
	CGPA        string   `json:"cgpa"`
	Grade       string   `json:"grade"`
	IssueDate   string   `json:"issueDate"`
	Issuer      string   `json:"issuer"`
	Status      string   `json:"status"`
	Docs        []string `json:"docs"`
}

type Document struct {
	DocID        string `json:"docId"`
	AadhaarHash  string `json:"aadhaarHash"`
	LinkedCertID string `json:"linkedCertId"`
	DocType      string `json:"docType"`
	DocName      string `json:"docName"`
	Hash         string `json:"hash"`
	UploadedBy   string `json:"uploadedBy"`
}

// ================= HELPER =================

func hashData(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

// ================= CREATE HOLDER =================

func (s *SmartContract) CreateHolder(ctx contractapi.TransactionContextInterface,
	aadhaar string, name string, dob string) error {

	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get MSP ID: %v", err)
	}

	if mspID != "Org1MSP" {
		return fmt.Errorf("Only Issuer Org can create holder")
	}

	aadhaarHash := hashData(aadhaar)

	existing, err := ctx.GetStub().GetState(aadhaarHash)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("Holder already exists")
	}

	holder := Holder{
		AadhaarHash: aadhaarHash,
		Name:        name,
		DOB:         dob,
		Certificates: []string{},
		Documents:    []string{},
	}

	bytes, err := json.Marshal(holder)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(aadhaarHash, bytes)
}

// ================= ISSUE CERTIFICATE =================

func (s *SmartContract) IssueCertificate(ctx contractapi.TransactionContextInterface,
	certID string, aadhaar string, studentName string,
	fatherName string, course string, branch string,
	university string, cgpa string, grade string, issueDate string) error {

	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get MSP ID: %v", err)
	}

	if mspID != "Org1MSP" {
		return fmt.Errorf("only Org1 can issue certificate")
	}

	existingCert, err := ctx.GetStub().GetState(certID)
	if err != nil {
		return err
	}
	if existingCert != nil {
		return fmt.Errorf("Certificate already exists")
	}

	aadhaarHash := hashData(aadhaar)

	holderBytes, err := ctx.GetStub().GetState(aadhaarHash)
	if err != nil || holderBytes == nil {
		return fmt.Errorf("Holder not found")
	}

	var holder Holder
	json.Unmarshal(holderBytes, &holder)

	cert := Certificate{
		CertID:      certID,
		AadhaarHash: aadhaarHash,
		StudentName: studentName,
		FatherName:  fatherName,
		Course:      course,
		Branch:      branch,
		University:  university,
		CGPA:        cgpa,
		Grade:       grade,
		IssueDate:   issueDate,
		Issuer:      mspID,
		Status:      "Issued",
		Docs:        []string{},
	}

	certBytes, _ := json.Marshal(cert)
	ctx.GetStub().PutState(certID, certBytes)

	holder.Certificates = append(holder.Certificates, certID)

	updatedHolder, _ := json.Marshal(holder)
	return ctx.GetStub().PutState(aadhaarHash, updatedHolder)
}

// ================= ADD DOCUMENT =================

func (s *SmartContract) AddDocument(ctx contractapi.TransactionContextInterface,
	docID string, aadhaar string, certID string,
	docType string, docName string, docData string) error {

	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return fmt.Errorf("failed to get MSP ID: %v", err)
	}

	if mspID != "Org1MSP" {
		return fmt.Errorf("only Org1 can add documents")
	}

	aadhaarHash := hashData(aadhaar)

	certBytes, err := ctx.GetStub().GetState(certID)
	if err != nil || certBytes == nil {
		return fmt.Errorf("Certificate not found")
	}

	var cert Certificate
	json.Unmarshal(certBytes, &cert)

	docHash := hashData(docData)

	doc := Document{
		DocID:        docID,
		AadhaarHash:  aadhaarHash,
		LinkedCertID: certID,
		DocType:      docType,
		DocName:      docName,
		Hash:         docHash,
		UploadedBy:   mspID,
	}

	docBytes, _ := json.Marshal(doc)
	ctx.GetStub().PutState(docID, docBytes)

	cert.Docs = append(cert.Docs, docID)
	newCertBytes, _ := json.Marshal(cert)
	ctx.GetStub().PutState(certID, newCertBytes)

	return nil
}

// ================= VERIFY =================

func (s *SmartContract) VerifyCertificate(ctx contractapi.TransactionContextInterface,
	certID string) (*Certificate, error) {

	mspID, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return nil, fmt.Errorf("failed to get MSP ID: %v", err)
	}

	// ✅ ONLY Org2 should verify
	if mspID != "Org2MSP" {
		return nil, fmt.Errorf("only Org2 can verify certificate")
	}

	certBytes, err := ctx.GetStub().GetState(certID)
	if err != nil || certBytes == nil {
		return nil, fmt.Errorf("Certificate not found")
	}

	var cert Certificate
	json.Unmarshal(certBytes, &cert)

	return &cert, nil
}

// ================= QUERY HOLDER =================

func (s *SmartContract) GetHolder(ctx contractapi.TransactionContextInterface,
	aadhaar string) (*Holder, error) {

	aadhaarHash := hashData(aadhaar)

	bytes, err := ctx.GetStub().GetState(aadhaarHash)
	if err != nil || bytes == nil {
		return nil, fmt.Errorf("Holder not found")
	}

	var holder Holder
	json.Unmarshal(bytes, &holder)

	return &holder, nil
}

// ================= MAIN =================

func main() {
	cc, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		panic(err)
	}
	cc.Start()
}