// Copyright 2026 - Brady Catherman
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package web

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/liquidgecka/homehub/config"
	"github.com/liquidgecka/homehub/database"
	"github.com/liquidgecka/homehub/dpms"
	"github.com/liquidgecka/homehub/ledger"
	"github.com/liquidgecka/homehub/photomanager"
	"github.com/liquidgecka/homehub/shopping"
)

func TestStart(t *testing.T) {
	t.Run("Server Disabled", func(t *testing.T) {
		var buf bytes.Buffer
		log.SetOutput(&buf)

		cfg := &config.AppConfig{WebServerPort: 0}
		Start(cfg)

		if !strings.Contains(buf.String(), "Web server is disabled") {
			t.Errorf(
				"Expected log message about disabled server, but got: %s",
				buf.String(),
			)
		}
	})
}

func TestHandleIndex(t *testing.T) {
	// Create a dummy template file
	tempDir := t.TempDir()
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: tempDir,
		},
	})
	os.WriteFile(tempDir+"/index.html", []byte("<h1>HomeHub Web</h1>"), 0644)

	req, err := http.NewRequest("GET", "/", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleIndex)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	expected := "<h1>HomeHub Web</h1>"
	if !strings.Contains(rr.Body.String(), expected) {
		t.Errorf("handler returned unexpected body: got %v want %s",
			rr.Body.String(), expected)
	}
}

func TestHandleShopping(t *testing.T) {
	// Set mock config pointing to real web templates directory
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
		Shopping: config.ShoppingConfig{
			Store: []config.StoreConfig{
				{Name: "Costco"},
				{Name: "Trader Joe's"},
			},
		},
	})

	// Mock database
	database.GetShoppingItems = func() ([]database.ShoppingItem, error) {
		return []database.ShoppingItem{
			{ID: 1, StoreID: 1, Name: "Eggs", Quantity: 2, Checked: false},
			{ID: 2, StoreID: 2, Name: "Bananas", Quantity: 1, Checked: true},
		}, nil
	}

	req, err := http.NewRequest("GET", "/shopping", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleShopping)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	body := rr.Body.String()
	hasTabs := strings.Contains(body, `data-tab="store-1"`) &&
		strings.Contains(body, `data-tab="store-2"`)
	if !hasTabs {
		t.Errorf("Expected store tabs in HTML body, got: %s", body)
	}
	if !strings.Contains(body, `data-tab="tab-new-store"`) {
		t.Errorf("Expected new store tab button in body, got: %s", body)
	}
	hasPanels := strings.Contains(body, `id="store-1"`) &&
		strings.Contains(body, `id="store-2"`)
	if !hasPanels {
		t.Errorf("Expected store panels in HTML body, got: %s", body)
	}

	// Test active store query param
	req2, err := http.NewRequest("GET", "/shopping?store_id=2", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Errorf(
			"handler returned wrong status code: got %v want %v",
			rr2.Code, http.StatusOK,
		)
	}
	body2 := rr2.Body.String()
	expectedActive := `class="shopping-tab-btn active" role="tab" ` +
		`data-tab="store-2"`
	if !strings.Contains(body2, expectedActive) &&
		!strings.Contains(body2, `class="shopping-tab-btn active"`) {
		t.Errorf("Expected store-2 tab to be active, body: %s", body2)
	}
}

func TestHandleAddShoppingItem(t *testing.T) {
	// Mock shopping.AddItem
	var addItemCalled bool
	shopping.AddItem = func(item database.ShoppingItem) error {
		addItemCalled = true
		return nil
	}

	form := url.Values{}
	form.Add("store_id", "1")
	form.Add("item_name", "Test Item")
	form.Add("quantity", "1")

	req, err := http.NewRequest(
		"POST", "/shopping/add-item",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAddShoppingItem)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}

	if !addItemCalled {
		t.Error("Expected shopping.AddItem to be called")
	}
}

func TestHandleAddStore(t *testing.T) {
	// Mock config.SaveConfig
	var saveConfigCalled bool
	config.SaveConfig = func(cfg *config.Config) error {
		saveConfigCalled = true
		return nil
	}

	form := url.Values{}
	form.Add("store_name", "New Store")

	req, err := http.NewRequest(
		"POST", "/shopping/add-store",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAddStore)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}

	if !saveConfigCalled {
		t.Error("Expected config.SaveConfig to be called")
	}
}

func TestHandleLedger(t *testing.T) {
	// Set mock config pointing to real web templates directory
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
	})

	originalRecalc := ledger.RecalculateBalances
	originalGetAccounts := ledger.GetAccounts
	originalGetRecords := ledger.GetLedgerRecords
	defer func() {
		ledger.RecalculateBalances = originalRecalc
		ledger.GetAccounts = originalGetAccounts
		ledger.GetLedgerRecords = originalGetRecords
	}()

	ledger.RecalculateBalances = func(accountID int) error {
		return nil
	}

	// Mock ledger with multiple accounts and records
	ledger.GetAccounts = func() ([]ledger.Account, error) {
		return []ledger.Account{
			{ID: 1, Name: "Checking", CurrentBalance: 500.50},
			{ID: 2, Name: "Savings", CurrentBalance: 1250.00},
		}, nil
	}
	ledger.GetLedgerRecords = func(
		accountID int,
	) ([]database.LedgerRecord, error) {
		if accountID == 1 {
			return []database.LedgerRecord{
				{
					ID:          10,
					AccountID:   1,
					Description: "Groceries",
					Amount:      50.0,
					Type:        database.Debit,
					Balance:     500.50,
					Timestamp:   time.Now(),
				},
			}, nil
		}
		return []database.LedgerRecord{}, nil
	}

	// Test default active account (first account)
	req, err := http.NewRequest("GET", "/ledger", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleLedger)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}

	body := rr.Body.String()
	hasTabs := strings.Contains(body, `data-tab="account-1"`) &&
		strings.Contains(body, `data-tab="account-2"`)
	if !hasTabs {
		t.Errorf("Expected ledger tabs in HTML body, got: %s", body)
	}
	hasPanels := strings.Contains(body, `id="account-1"`) &&
		strings.Contains(body, `id="account-2"`)
	if !hasPanels {
		t.Errorf("Expected ledger panels in HTML body, got: %s", body)
	}

	if !strings.Contains(body, "$1,250.00") {
		t.Errorf("Expected comma formatted balance $1,250.00 in body, got: %s", body)
	}

	// Test query param for account 2
	req2, err := http.NewRequest("GET", "/ledger?account_id=2", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)
	if rr2.Code != http.StatusOK {
		t.Errorf(
			"handler returned wrong status code: got %v want %v",
			rr2.Code, http.StatusOK,
		)
	}
	body2 := rr2.Body.String()
	expectedActive := `class="ledger-tab-btn active" role="tab" ` +
		`data-tab="account-2"`
	if !strings.Contains(body2, expectedActive) &&
		!strings.Contains(body2, `class="ledger-tab-btn active"`) {
		t.Errorf("Expected account-2 tab to be active, body: %s", body2)
	}
}

func TestHandleAddLedger(t *testing.T) {
	// Mock ledger.AddAccount
	originalAdd := ledger.AddAccount
	defer func() { ledger.AddAccount = originalAdd }()

	var addAccountCalled bool
	ledger.AddAccount = func(name string, initialBalance float64) error {
		addAccountCalled = true
		return nil
	}

	form := url.Values{}
	form.Add("ledger_name", "New Ledger")
	form.Add("initial_balance", "100")

	req, err := http.NewRequest(
		"POST", "/ledger/add-ledger",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAddLedger)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}

	if !addAccountCalled {
		t.Error("Expected ledger.AddAccount to be called")
	}
}

func TestHandleAddLedgerRecord(t *testing.T) {
	originalAdd := ledger.AddLedgerRecord
	defer func() { ledger.AddLedgerRecord = originalAdd }()

	var addLedgerRecordCalled bool
	ledger.AddLedgerRecord = func(record database.LedgerRecord) (int, error) {
		addLedgerRecordCalled = true
		return 1, nil
	}

	form := url.Values{}
	form.Add("account_id", "1")
	form.Add("description", "Test Record")
	form.Add("amount", "10")
	form.Add("type", "debit")

	req, err := http.NewRequest(
		"POST", "/ledger/add-record",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAddLedgerRecord)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}

	if !addLedgerRecordCalled {
		t.Error("Expected ledger.AddLedgerRecord to be called")
	}
}

func TestHandleEditLedgerRecord(t *testing.T) {
	originalGet := ledger.GetLedgerRecordByID
	originalUpdate := ledger.UpdateLedgerRecord
	defer func() {
		ledger.GetLedgerRecordByID = originalGet
		ledger.UpdateLedgerRecord = originalUpdate
	}()

	ledger.GetLedgerRecordByID = func(id int) (database.LedgerRecord, error) {
		return database.LedgerRecord{
			ID:          id,
			AccountID:   1,
			Description: "Old Desc",
			Amount:      15.0,
			Type:        database.Debit,
		}, nil
	}

	var updatedRecord database.LedgerRecord
	ledger.UpdateLedgerRecord = func(record database.LedgerRecord) error {
		updatedRecord = record
		return nil
	}

	form := url.Values{}
	form.Add("description", "Dog poop")
	form.Add("amount", "20.00")
	form.Add("type", "credit")
	form.Add("timestamp", "2026-09-13T10:00")

	req, err := http.NewRequest(
		"POST", "/ledger/edit-record/7",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleEditLedgerRecord)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			rr.Code, http.StatusFound)
	}
	if updatedRecord.Description != "Dog poop" || updatedRecord.Type != database.Credit || updatedRecord.Amount != 20.00 {
		t.Errorf("Unexpected updated record: %+v", updatedRecord)
	}
}

func TestHandleDeleteLedgerRecord(t *testing.T) {
	originalGet := ledger.GetLedgerRecordByID
	originalDelete := ledger.DeleteLedgerRecord
	defer func() {
		ledger.GetLedgerRecordByID = originalGet
		ledger.DeleteLedgerRecord = originalDelete
	}()

	ledger.GetLedgerRecordByID = func(id int) (database.LedgerRecord, error) {
		return database.LedgerRecord{
			ID:        id,
			AccountID: 1,
		}, nil
	}

	var deletedID int
	ledger.DeleteLedgerRecord = func(id int) error {
		deletedID = id
		return nil
	}

	req, err := http.NewRequest("POST", "/ledger/delete-record/7", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleDeleteLedgerRecord)
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			rr.Code, http.StatusFound)
	}
	if deletedID != 7 {
		t.Errorf("Expected deleted ID 7, got %d", deletedID)
	}
}

func TestHandleReminders(t *testing.T) {
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
	})

	origGet := database.GetRemindersDB
	defer func() { database.GetRemindersDB = origGet }()

	database.GetRemindersDB = func() ([]database.Reminder, error) {
		return []database.Reminder{
			{
				ID:       1,
				Title:    "Feed dogs lunch",
				Subtitle: "daisy: 3 3/4 cups, Gordo 3/4 cup",
				Time:     "12:00",
				Days:     "Everyday",
				Enabled:  true,
			},
			{
				ID:      2,
				Title:   "Take out trash",
				Time:    "19:00",
				Days:    "Weekdays",
				Enabled: true,
			},
		}, nil
	}

	req, err := http.NewRequest("GET", "/reminders", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleReminders)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf(
			"handler returned wrong status code: got %v want %v",
			status, http.StatusOK,
		)
	}
	body := rr.Body.String()
	if !strings.Contains(body, "Feed dogs lunch") {
		t.Errorf("missing reminder title: %s", body)
	}
	if !strings.Contains(body, "daisy: 3 3/4 cups, Gordo 3/4 cup") {
		t.Errorf("missing reminder subtitle: %s", body)
	}
	subCount := strings.Count(body, `<div class="reminder-subtitle">`)
	if subCount != 1 {
		t.Errorf(
			"expected subtitle div only when set, got %d",
			subCount,
		)
	}
}

func TestHandleAddReminderWeb(t *testing.T) {
	origAdd := database.AddReminderDB
	defer func() { database.AddReminderDB = origAdd }()

	var addedRem database.Reminder
	var addCalled bool
	database.AddReminderDB = func(r database.Reminder) (int, error) {
		addCalled = true
		addedRem = r
		return 1, nil
	}

	form := url.Values{}
	form.Add("title", "Feed dogs lunch")
	form.Add("subtitle", "daisy: 3 3/4 cups, Gordo 3/4 cup")
	form.Add("time", "12:00")
	form.Add("days", "Everyday")

	req, err := http.NewRequest(
		"POST", "/reminders/add",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAddReminderWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf(
			"handler returned wrong status code: got %v want %v",
			status, http.StatusFound,
		)
	}
	if !addCalled {
		t.Error("Expected AddReminderDB to be called")
	}
	if addedRem.Title != "Feed dogs lunch" ||
		addedRem.Subtitle != "daisy: 3 3/4 cups, Gordo 3/4 cup" {
		t.Errorf("Unexpected added reminder: %+v", addedRem)
	}
}

func TestHandleEditReminderWeb(t *testing.T) {
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
	})

	origGet := database.GetReminderByIDDB
	origUpdate := database.UpdateReminderDB
	defer func() {
		database.GetReminderByIDDB = origGet
		database.UpdateReminderDB = origUpdate
	}()

	var updatedRem database.Reminder
	var updateCalled bool
	database.GetReminderByIDDB = func(id int) (database.Reminder, error) {
		return database.Reminder{
			ID:       1,
			Title:    "Feed dogs lunch",
			Subtitle: "daisy: 3 3/4 cups, Gordo 3/4 cup",
			Time:     "12:00",
			Days:     "Everyday",
		}, nil
	}
	database.UpdateReminderDB = func(r database.Reminder) error {
		updateCalled = true
		updatedRem = r
		return nil
	}

	// Verify GET edit page populates subtitle field.
	getReq, _ := http.NewRequest("GET", "/reminders/edit/1", nil)
	getRR := httptest.NewRecorder()
	handleEditReminderWeb(getRR, getReq)
	if getRR.Code != http.StatusOK {
		t.Fatalf("GET /reminders/edit/1 got %d, want 200", getRR.Code)
	}
	editBody := getRR.Body.String()
	if !strings.Contains(editBody, "daisy: 3 3/4 cups, Gordo 3/4 cup") {
		t.Errorf("expected edit page to include existing subtitle")
	}

	form := url.Values{}
	form.Add("title", "Feed dogs & cats")
	form.Add("subtitle", "Daisy: 3 cups, Gordo: 1/2 cup")
	form.Add("time", "08:30")
	form.Add("days", "Everyday")

	req, err := http.NewRequest(
		"POST", "/reminders/edit/1",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleEditReminderWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf(
			"handler returned wrong status code: got %v want %v",
			status, http.StatusFound,
		)
	}
	if !updateCalled {
		t.Error("Expected UpdateReminderDB to be called")
	}
	if updatedRem.Title != "Feed dogs & cats" ||
		updatedRem.Subtitle != "Daisy: 3 cups, Gordo: 1/2 cup" {
		t.Errorf("Unexpected updated reminder: %+v", updatedRem)
	}
}

func TestHandlePhotosPagination(t *testing.T) {
	tempDir := t.TempDir()
	photosDir := t.TempDir()
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: tempDir,
		},
		LocalPhotos: config.LocalPhotosConfig{
			Directory: photosDir,
		},
	})
	// Create dummy template file
	tmplContent := `Photos: {{len .Photos}}, CurrentPage: {{.CurrentPage}}, ` +
		`TotalPages: {{.TotalPages}}, PerPage: {{.PerPage}}`
	os.WriteFile(tempDir+"/photos.html", []byte(tmplContent), 0644)

	// Create 5 dummy image files
	for i := 1; i <= 5; i++ {
		imgName := fmt.Sprintf("/img%d.jpg", i)
		os.WriteFile(photosDir+imgName, []byte("dummy"), 0644)
	}

	req, err := http.NewRequest("GET", "/photos?page=2&per_page=2", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handlePhotos)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf(
			"handler returned wrong status code: got %v want %v",
			status, http.StatusOK,
		)
	}

	expected := "Photos: 2, CurrentPage: 2, TotalPages: 3, PerPage: 2"
	if !strings.Contains(rr.Body.String(), expected) {
		t.Errorf(
			"handler returned unexpected body: got %q want %q",
			rr.Body.String(), expected,
		)
	}
}

func TestHandlePhotoUpload(t *testing.T) {
	tempDir := t.TempDir()
	photosDir := t.TempDir()
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: tempDir,
		},
		LocalPhotos: config.LocalPhotosConfig{
			Directory: photosDir,
		},
	})
	uploadTmplPath := filepath.Join(tempDir, "photos_upload.html")
	os.WriteFile(uploadTmplPath, []byte("<h1>Upload Photo</h1>"), 0644)

	t.Run("GET Request", func(t *testing.T) {
		req, err := http.NewRequest("GET", "/photos/upload", nil)
		if err != nil {
			t.Fatal(err)
		}
		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected status OK, got %v", rr.Code)
		}
		if !strings.Contains(rr.Body.String(), "<h1>Upload Photo</h1>") {
			t.Errorf(
				"Expected body to contain template content, got: %s",
				rr.Body.String(),
			)
		}
	})

	t.Run("POST Single Photo", func(t *testing.T) {
		origAddPhoto := photomanager.AddPhoto
		defer func() { photomanager.AddPhoto = origAddPhoto }()

		var savedFiles []string
		photomanager.AddPhoto = func(
			filename string, data []byte, localPhotosDir string,
		) error {
			savedFiles = append(savedFiles, filename)
			return nil
		}

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("photo_file", "test1.jpg")
		if err != nil {
			t.Fatal(err)
		}
		part.Write([]byte("fake image data 1"))
		writer.Close()

		req, err := http.NewRequest("POST", "/photos/upload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusFound {
			t.Errorf("Expected status 302 redirect, got %v", rr.Code)
		}
		if len(savedFiles) != 1 || savedFiles[0] != "test1.jpg" {
			t.Errorf("Expected test1.jpg to be saved, got %v", savedFiles)
		}
	})

	t.Run("POST Multiple Photos", func(t *testing.T) {
		origAddPhoto := photomanager.AddPhoto
		defer func() { photomanager.AddPhoto = origAddPhoto }()

		var savedFiles []string
		photomanager.AddPhoto = func(
			filename string, data []byte, localPhotosDir string,
		) error {
			savedFiles = append(savedFiles, filename)
			return nil
		}

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part1, err := writer.CreateFormFile("photo_files", "vacation1.jpg")
		if err != nil {
			t.Fatal(err)
		}
		part1.Write([]byte("fake image 1"))

		part2, err := writer.CreateFormFile("photo_files", "vacation2.png")
		if err != nil {
			t.Fatal(err)
		}
		part2.Write([]byte("fake image 2"))

		part3, err := writer.CreateFormFile("photo_files", "vacation3.jpeg")
		if err != nil {
			t.Fatal(err)
		}
		part3.Write([]byte("fake image 3"))

		writer.Close()

		req, err := http.NewRequest("POST", "/photos/upload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusFound {
			t.Errorf("Expected status 302 redirect, got %v", rr.Code)
		}
		if len(savedFiles) != 3 {
			t.Fatalf("Expected 3 files saved, got %d: %v", len(savedFiles), savedFiles)
		}
		expectedSaved := []string{
			"vacation1.jpg", "vacation2.png", "vacation3.jpeg",
		}
		if !reflect.DeepEqual(savedFiles, expectedSaved) {
			t.Errorf("Unexpected saved files: %v", savedFiles)
		}
	})

	t.Run("POST Zip Archive", func(t *testing.T) {
		origAddPhoto := photomanager.AddPhoto
		defer func() { photomanager.AddPhoto = origAddPhoto }()

		var savedFiles []string
		photomanager.AddPhoto = func(
			filename string, data []byte, localPhotosDir string,
		) error {
			savedFiles = append(savedFiles, filename)
			return nil
		}

		zipBuf := &bytes.Buffer{}
		zw := zip.NewWriter(zipBuf)

		f1, err := zw.Create("summer.jpg")
		if err != nil {
			t.Fatal(err)
		}
		f1.Write([]byte("jpeg content"))

		f2, err := zw.Create("subfolder/beach.png")
		if err != nil {
			t.Fatal(err)
		}
		f2.Write([]byte("png content"))

		f3, err := zw.Create("notes.txt")
		if err != nil {
			t.Fatal(err)
		}
		f3.Write([]byte("text content"))

		f4, err := zw.Create("__MACOSX/._summer.jpg")
		if err != nil {
			t.Fatal(err)
		}
		f4.Write([]byte("mac metadata"))

		zw.Close()

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile(
			"photo_files", "vacation.zip",
		)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(zipBuf.Bytes())
		writer.Close()

		req, err := http.NewRequest("POST", "/photos/upload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusFound {
			t.Errorf("Expected status 302 redirect, got %v", rr.Code)
		}
		expectedSaved := []string{"summer.jpg", "beach.png"}
		if !reflect.DeepEqual(savedFiles, expectedSaved) {
			t.Errorf("Expected %v, got %v", expectedSaved, savedFiles)
		}
	})

	t.Run("POST Zip Archive Without Photos", func(t *testing.T) {
		zipBuf := &bytes.Buffer{}
		zw := zip.NewWriter(zipBuf)
		f, err := zw.Create("readme.txt")
		if err != nil {
			t.Fatal(err)
		}
		f.Write([]byte("no images here"))
		zw.Close()

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile(
			"photo_files", "empty.zip",
		)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(zipBuf.Bytes())
		writer.Close()

		req, err := http.NewRequest("POST", "/photos/upload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusInternalServerError {
			t.Errorf(
				"Expected status 500 for zip without photos, got %v",
				rr.Code,
			)
		}
	})

	t.Run("POST Zip Archive Streamed to Disk", func(t *testing.T) {
		origAddPhoto := photomanager.AddPhoto
		defer func() { photomanager.AddPhoto = origAddPhoto }()

		var savedFiles []string
		photomanager.AddPhoto = func(
			filename string, data []byte, localPhotosDir string,
		) error {
			savedFiles = append(savedFiles, filename)
			return nil
		}

		zipBuf := &bytes.Buffer{}
		zw := zip.NewWriter(zipBuf)

		f1, err := zw.Create("photo1.jpg")
		if err != nil {
			t.Fatal(err)
		}
		f1.Write([]byte("valid photo content 1"))

		f2, err := zw.Create("nested/folder/photo2.png")
		if err != nil {
			t.Fatal(err)
		}
		f2.Write([]byte("valid photo content 2"))

		zw.Close()

		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile(
			"photo_files", "large_album.zip",
		)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(zipBuf.Bytes())
		writer.Close()

		req, err := http.NewRequest("POST", "/photos/upload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusFound {
			t.Errorf("Expected status 302 redirect, got %v", rr.Code)
		}
		expectedSaved := []string{"photo1.jpg", "photo2.png"}
		if !reflect.DeepEqual(savedFiles, expectedSaved) {
			t.Errorf("Expected %v, got %v", expectedSaved, savedFiles)
		}
	})

	t.Run("POST Empty Request", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		writer.Close()

		req, err := http.NewRequest("POST", "/photos/upload", body)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", writer.FormDataContentType())

		rr := httptest.NewRecorder()
		handler := http.HandlerFunc(handlePhotoUpload)
		handler.ServeHTTP(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400 Bad Request, got %v", rr.Code)
		}
	})
}

func TestHandlePhotosSorting(t *testing.T) {
	tempDir := t.TempDir()
	photosDir := t.TempDir()

	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: tempDir,
		},
		LocalPhotos: config.LocalPhotosConfig{
			Directory: photosDir,
		},
	})

	tmplContent := `{{.CurrentSort}}:{{range .Photos}}{{.Filename}},{{end}}`
	os.WriteFile(filepath.Join(tempDir, "photos.html"), []byte(tmplContent), 0644)

	// Create test image files with staggered mod times
	f1 := filepath.Join(photosDir, "c_photo.jpg")
	f2 := filepath.Join(photosDir, "a_photo.jpg")
	f3 := filepath.Join(photosDir, "b_photo.jpg")

	os.WriteFile(f1, []byte("data1"), 0644)
	time.Sleep(10 * time.Millisecond)
	os.WriteFile(f2, []byte("data2"), 0644)
	time.Sleep(10 * time.Millisecond)
	os.WriteFile(f3, []byte("data3"), 0644)

	// 1. Sort by name ascending (default for name)
	t.Run("Sort by Name Ascending", func(t *testing.T) {
		req, _ := http.NewRequest(
			"GET", "/photos?sort=name&order=asc", nil,
		)
		rr := httptest.NewRecorder()
		handlePhotos(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK, got %d", rr.Code)
		}
		expected := "name:a_photo.jpg,b_photo.jpg,c_photo.jpg,"
		if rr.Body.String() != expected {
			t.Errorf("Expected %q, got %q", expected, rr.Body.String())
		}
	})

	// 2. Sort by name descending
	t.Run("Sort by Name Descending", func(t *testing.T) {
		req, _ := http.NewRequest(
			"GET", "/photos?sort=name&order=desc", nil,
		)
		rr := httptest.NewRecorder()
		handlePhotos(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK, got %d", rr.Code)
		}
		expected := "name:c_photo.jpg,b_photo.jpg,a_photo.jpg,"
		if rr.Body.String() != expected {
			t.Errorf("Expected %q, got %q", expected, rr.Body.String())
		}
	})

	// 3. Sort by upload date descending (default)
	t.Run("Sort by Upload Date Descending", func(t *testing.T) {
		req, _ := http.NewRequest(
			"GET", "/photos?sort=date_upload&order=desc", nil,
		)
		rr := httptest.NewRecorder()
		handlePhotos(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK, got %d", rr.Code)
		}
		expected := "date_upload:b_photo.jpg,a_photo.jpg,c_photo.jpg,"
		if rr.Body.String() != expected {
			t.Errorf("Expected %q, got %q", expected, rr.Body.String())
		}
	})

	// 4. Sort by upload date ascending (oldest first)
	t.Run("Sort by Upload Date Ascending", func(t *testing.T) {
		req, _ := http.NewRequest(
			"GET", "/photos?sort=date_upload&order=asc", nil,
		)
		rr := httptest.NewRecorder()
		handlePhotos(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK, got %d", rr.Code)
		}
		expected := "date_upload:c_photo.jpg,a_photo.jpg,b_photo.jpg,"
		if rr.Body.String() != expected {
			t.Errorf("Expected %q, got %q", expected, rr.Body.String())
		}
	})

	// 5. Sort by metadata date (default)
	t.Run("Sort by Metadata Date Default", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/photos", nil)
		rr := httptest.NewRecorder()
		handlePhotos(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK, got %d", rr.Code)
		}
		if !strings.HasPrefix(rr.Body.String(), "date_meta:") {
			t.Errorf("Expected date_meta default, got %q", rr.Body.String())
		}
	})
}

func TestHandlePhotoUploadDeduplication(t *testing.T) {
	tempDir := t.TempDir()
	photosDir := t.TempDir()

	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: tempDir,
		},
		LocalPhotos: config.LocalPhotosConfig{
			Directory: photosDir,
		},
	})
	os.WriteFile(
		filepath.Join(tempDir, "photos_upload.html"),
		[]byte("<h1>Upload</h1>"), 0644,
	)

	origAddPhoto := photomanager.AddPhoto
	defer func() { photomanager.AddPhoto = origAddPhoto }()

	callCount := 0
	photomanager.AddPhoto = func(
		filename string, data []byte, localPhotosDir string,
	) error {
		callCount++
		if filename == "duplicate.jpg" {
			return photomanager.ErrDuplicatePhoto
		}
		return nil
	}

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	p1, _ := writer.CreateFormFile("photo_files", "duplicate.jpg")
	p1.Write([]byte("dup content"))
	p2, _ := writer.CreateFormFile("photo_files", "fresh.jpg")
	p2.Write([]byte("fresh content"))
	writer.Close()

	req, _ := http.NewRequest("POST", "/photos/upload", body)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	rr := httptest.NewRecorder()
	handlePhotoUpload(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf(
			"Expected 302 redirect for batch with duplicate, got %d",
			rr.Code,
		)
	}
	if callCount != 2 {
		t.Errorf("Expected AddPhoto to be called twice, got %d", callCount)
	}
}

func TestHandleAppRestartAndQuit(t *testing.T) {
	t.Run("POST /app/restart", func(t *testing.T) {
		restartChan := make(chan bool, 1)

		appLifecycleMu.Lock()
		origRestart := appRestarter
		appRestarter = func() {
			select {
			case restartChan <- true:
			default:
			}
		}
		appLifecycleMu.Unlock()

		defer func() {
			appLifecycleMu.Lock()
			appRestarter = origRestart
			appLifecycleMu.Unlock()
		}()

		req, _ := http.NewRequest("POST", "/app/restart", nil)
		rr := httptest.NewRecorder()
		handleAppRestart(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected 200 OK, got %d", rr.Code)
		}
		var resp map[string]string
		if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
			t.Fatalf("Failed to decode json response: %v", err)
		}
		if resp["status"] != "restarting" {
			t.Errorf("Expected status 'restarting', got %q", resp["status"])
		}

		select {
		case <-restartChan:
			// Success
		case <-time.After(2 * time.Second):
			t.Errorf("Expected appRestarter to be invoked")
		}
	})

	t.Run("POST /app/quit", func(t *testing.T) {
		quitChan := make(chan bool, 1)

		appLifecycleMu.Lock()
		origQuit := appQuitter
		appQuitter = func() {
			select {
			case quitChan <- true:
			default:
			}
		}
		appLifecycleMu.Unlock()

		defer func() {
			appLifecycleMu.Lock()
			appQuitter = origQuit
			appLifecycleMu.Unlock()
		}()

		req, _ := http.NewRequest("POST", "/app/quit", nil)
		rr := httptest.NewRecorder()
		handleAppQuit(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected 200 OK, got %d", rr.Code)
		}
		var resp map[string]string
		if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
			t.Fatalf("Failed to decode json response: %v", err)
		}
		if resp["status"] != "quitting" {
			t.Errorf("Expected status 'quitting', got %q", resp["status"])
		}

		select {
		case <-quitChan:
			// Success
		case <-time.After(2 * time.Second):
			t.Errorf("Expected appQuitter to be invoked")
		}
	})

	t.Run("GET /app/restart Method Not Allowed", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/app/restart", nil)
		rr := httptest.NewRecorder()
		handleAppRestart(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected 405 Method Not Allowed, got %d", rr.Code)
		}
	})

	t.Run("GET /app/quit Method Not Allowed", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/app/quit", nil)
		rr := httptest.NewRecorder()
		handleAppQuit(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected 405 Method Not Allowed, got %d", rr.Code)
		}
	})
}

func TestGetStorageInfoAndFormatting(t *testing.T) {
	tempDir := t.TempDir()

	// Create test photo file
	photoFile := filepath.Join(tempDir, "sample.jpg")
	os.WriteFile(photoFile, []byte("some-image-data"), 0644)

	info := GetStorageInfo(tempDir)
	if info.PhotoCount != 1 {
		t.Errorf("Expected PhotoCount 1, got %d", info.PhotoCount)
	}

	// Test formatStorageBytes
	if formatted := formatStorageBytes(500); formatted != "500 B" {
		t.Errorf("Expected '500 B', got %q", formatted)
	}
	if formatted := formatStorageBytes(1024); formatted != "1.0 KB" {
		t.Errorf("Expected '1.0 KB', got %q", formatted)
	}
	if formatted := formatStorageBytes(1024 * 1024 * 5); formatted != "5.0 MB" {
		t.Errorf("Expected '5.0 MB', got %q", formatted)
	}
}

func TestHandleTogglePhotoActionsWithOrder(t *testing.T) {
	_, cleanupDB, err := database.NewTestDB()
	if err != nil {
		t.Fatalf("NewTestDB failed: %v", err)
	}
	defer cleanupDB()

	tempDir := t.TempDir()
	config.SetMockConfig(config.Config{
		LocalPhotos: config.LocalPhotosConfig{
			Directory: tempDir,
		},
	})

	photoPath := filepath.Join(tempDir, "photo.jpg")
	os.WriteFile(photoPath, []byte("data"), 0644)

	t.Run("Toggle Favorite with Sort and Order", func(t *testing.T) {
		form := url.Values{}
		form.Set("page", "2")
		form.Set("per_page", "12")
		form.Set("sort", "name")
		form.Set("order", "asc")

		req, _ := http.NewRequest(
			"POST", "/photos/toggle-favorite/photo.jpg",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		handleTogglePhotoFavorite(rr, req)
		if rr.Code != http.StatusFound {
			t.Fatalf("Expected 302 redirect, got %d", rr.Code)
		}
		expectedLoc := "/photos?page=2&per_page=12&sort=name&order=asc"
		if loc := rr.Header().Get("Location"); loc != expectedLoc {
			t.Errorf("Expected Location %q, got %q", expectedLoc, loc)
		}
	})

	t.Run("Toggle Hidden with Sort and Order", func(t *testing.T) {
		form := url.Values{}
		form.Set("page", "3")
		form.Set("per_page", "24")
		form.Set("sort", "date_upload")
		form.Set("order", "desc")

		req, _ := http.NewRequest(
			"POST", "/photos/toggle-hidden/photo.jpg",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		handleTogglePhotoHidden(rr, req)
		if rr.Code != http.StatusFound {
			t.Fatalf("Expected 302 redirect, got %d", rr.Code)
		}
		expectedLoc := "/photos?page=3&per_page=24&sort=date_upload&order=desc"
		if loc := rr.Header().Get("Location"); loc != expectedLoc {
			t.Errorf("Expected Location %q, got %q", expectedLoc, loc)
		}
	})

	t.Run("Delete Photo with Sort and Order", func(t *testing.T) {
		form := url.Values{}
		form.Set("page", "1")
		form.Set("per_page", "24")
		form.Set("sort", "name")
		form.Set("order", "desc")

		req, _ := http.NewRequest(
			"POST", "/photos/delete/photo.jpg",
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()

		handleDeletePhoto(rr, req)
		if rr.Code != http.StatusFound {
			t.Fatalf("Expected 302 redirect, got %d", rr.Code)
		}
		expectedLoc := "/photos?page=1&per_page=24&sort=name&order=desc"
		if loc := rr.Header().Get("Location"); loc != expectedLoc {
			t.Errorf("Expected Location %q, got %q", expectedLoc, loc)
		}
	})
}

func TestHandleBackups(t *testing.T) {
	tempHome := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tempHome)
	defer os.Setenv("HOME", origHome)

	backupDir := filepath.Join(tempHome, "backups")
	os.MkdirAll(backupDir, 0700)

	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
		Database: config.DatabaseConfig{
			BackupDirectory: backupDir,
		},
	})

	req, err := http.NewRequest("GET", "/backups", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handleBackups(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", rr.Code)
	}
	if !strings.Contains(rr.Body.String(), "Database Backups &amp; Restore") {
		t.Errorf(
			"Expected backups page header, got body: %s",
			rr.Body.String(),
		)
	}
}

func TestHandleCreateAndDownloadAndRestoreBackup(t *testing.T) {
	tempHome := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tempHome)
	defer os.Setenv("HOME", origHome)

	// Create dummy homehub.db
	dbDir := filepath.Join(tempHome, ".local", "share", "homehub")
	os.MkdirAll(dbDir, 0700)
	sqliteHeader := []byte("SQLite format 3\x00dummy-data")
	os.WriteFile(filepath.Join(dbDir, "homehub.db"), sqliteHeader, 0600)

	backupDir := filepath.Join(tempHome, "backups")
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
		Database: config.DatabaseConfig{
			BackupDirectory: backupDir,
		},
	})

	// Test handleCreateBackup
	reqCreate, _ := http.NewRequest("POST", "/backups/create", nil)
	rrCreate := httptest.NewRecorder()
	handleCreateBackup(rrCreate, reqCreate)

	if rrCreate.Code != http.StatusSeeOther {
		t.Fatalf("Expected 303 redirect, got %d", rrCreate.Code)
	}

	backups, err := database.ListBackups(backupDir)
	if err != nil || len(backups) == 0 {
		t.Fatalf("Expected backup created, found: %v", backups)
	}
	createdFilename := backups[0].Filename

	// Test handleDownloadBackup
	reqDown, _ := http.NewRequest(
		"GET", "/backups/download?filename="+createdFilename, nil,
	)
	rrDown := httptest.NewRecorder()
	handleDownloadBackup(rrDown, reqDown)

	if rrDown.Code != http.StatusOK {
		t.Fatalf("Expected 200 OK on download, got %d", rrDown.Code)
	}
	if rrDown.Header().Get("Content-Type") != "application/zip" {
		t.Errorf(
			"Expected application/zip, got %s",
			rrDown.Header().Get("Content-Type"),
		)
	}

	// Test handleRestoreBackup
	form := url.Values{}
	form.Set("filename", createdFilename)
	reqRestore, _ := http.NewRequest(
		"POST", "/backups/restore", strings.NewReader(form.Encode()),
	)
	reqRestore.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rrRestore := httptest.NewRecorder()
	handleRestoreBackup(rrRestore, reqRestore)

	if rrRestore.Code != http.StatusSeeOther {
		t.Fatalf(
			"Expected 303 redirect on restore, got %d",
			rrRestore.Code,
		)
	}

	// Test handleDeleteBackup
	reqDel, _ := http.NewRequest(
		"POST", "/backups/delete", strings.NewReader(form.Encode()),
	)
	reqDel.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rrDel := httptest.NewRecorder()
	handleDeleteBackup(rrDel, reqDel)

	if rrDel.Code != http.StatusSeeOther {
		t.Fatalf("Expected 303 redirect on delete, got %d", rrDel.Code)
	}

	backupsAfterDel, _ := database.ListBackups(backupDir)
	if len(backupsAfterDel) != 0 {
		t.Fatalf(
			"Expected 0 backups after delete, got %d",
			len(backupsAfterDel),
		)
	}
}

func TestHandleUploadBackup(t *testing.T) {
	tempHome := t.TempDir()
	origHome := os.Getenv("HOME")
	os.Setenv("HOME", tempHome)
	defer os.Setenv("HOME", origHome)

	backupDir := filepath.Join(tempHome, "backups")
	config.SetMockConfig(config.Config{
		Database: config.DatabaseConfig{
			BackupDirectory: backupDir,
		},
	})

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("backup_file", "manual_backup.zip")
	if err != nil {
		t.Fatal(err)
	}
	part.Write([]byte("PK\x03\x04dummyzipcontent"))
	writer.Close()

	req, _ := http.NewRequest("POST", "/backups/upload", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	rr := httptest.NewRecorder()

	handleUploadBackup(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("Expected 303 redirect on upload, got %d", rr.Code)
	}

	dest := filepath.Join(backupDir, "manual_backup.zip")
	if _, err := os.Stat(dest); err != nil {
		t.Fatalf("Expected uploaded file in backup directory: %v", err)
	}
}

func TestSanitizePhotoFilename(t *testing.T) {
	tests := []struct {
		input    string
		valid    bool
		expected string
	}{
		{"photo.jpg", true, "photo.jpg"},
		{"my_image_123.png", true, "my_image_123.png"},
		{"", false, ""},
		{".", false, ""},
		{"..", false, ""},
		{"../../etc/passwd", false, ""},
		{"sub/photo.jpg", false, ""},
		{"sub\\photo.jpg", false, ""},
	}

	for _, tc := range tests {
		res, err := sanitizePhotoFilename(tc.input)
		if tc.valid {
			if err != nil || res != tc.expected {
				t.Errorf(
					"Expected %q with no error, got %q (err: %v)",
					tc.expected, res, err,
				)
			}
		} else {
			if err == nil {
				t.Errorf(
					"Expected error for input %q, got nil (%q)",
					tc.input, res,
				)
			}
		}
	}
}

func TestCSRFProtectionMiddleware(t *testing.T) {
	dummyHandler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("ok"))
		},
	)
	mw := csrfProtectionMiddleware(dummyHandler)

	t.Run("Allow GET Request", func(t *testing.T) {
		req, _ := http.NewRequest("GET", "/app/restart", nil)
		rr := httptest.NewRecorder()
		mw.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("Expected 200 for GET, got %d", rr.Code)
		}
	})

	t.Run("Allow Matching Host Origin", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/app/restart", nil)
		req.Host = "homehub.local:8080"
		req.Header.Set("Origin", "http://homehub.local:8080")
		rr := httptest.NewRecorder()
		mw.ServeHTTP(rr, req)
		if rr.Code != http.StatusOK {
			t.Errorf("Expected 200 for matching Origin, got %d", rr.Code)
		}
	})

	t.Run("Block Cross-Site Sec-Fetch-Site", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/app/restart", nil)
		req.Host = "homehub.local:8080"
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		rr := httptest.NewRecorder()
		mw.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("Expected 403 for cross-site fetch, got %d", rr.Code)
		}
	})

	t.Run("Block Mismatched Origin", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/app/restart", nil)
		req.Host = "homehub.local:8080"
		req.Header.Set("Origin", "http://attacker.com")
		rr := httptest.NewRecorder()
		mw.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("Expected 403 for mismatched Origin, got %d", rr.Code)
		}
	})

	t.Run("Block Mismatched Referer", func(t *testing.T) {
		req, _ := http.NewRequest("POST", "/app/restart", nil)
		req.Host = "homehub.local:8080"
		req.Header.Set("Referer", "http://attacker.com/evil.html")
		rr := httptest.NewRecorder()
		mw.ServeHTTP(rr, req)
		if rr.Code != http.StatusForbidden {
			t.Errorf("Expected 403 for mismatched Referer, got %d", rr.Code)
		}
	})
}

func TestPhotoPathTraversalHandlers(t *testing.T) {
	tempDir := t.TempDir()
	config.SetMockConfig(config.Config{
		LocalPhotos: config.LocalPhotosConfig{
			Directory: tempDir,
		},
	})

	t.Run("Thumbnail Traversal", func(t *testing.T) {
		req, _ := http.NewRequest(
			"GET", "/photos/thumbnail/../../etc/passwd", nil,
		)
		rr := httptest.NewRecorder()
		handlePhotoThumbnail(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected 400 Bad Request, got %d", rr.Code)
		}
	})

	t.Run("Fullsize Traversal", func(t *testing.T) {
		req, _ := http.NewRequest(
			"GET", "/photos/fullsize/../../etc/passwd", nil,
		)
		rr := httptest.NewRecorder()
		handlePhotoFullsize(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected 400 Bad Request, got %d", rr.Code)
		}
	})

	t.Run("Delete Traversal", func(t *testing.T) {
		req, _ := http.NewRequest(
			"POST", "/photos/delete/../../etc/passwd", nil,
		)
		rr := httptest.NewRecorder()
		handleDeletePhoto(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("Expected 400 Bad Request, got %d", rr.Code)
		}
	})
}

func TestHandleCelebrations(t *testing.T) {
	tempDir := t.TempDir()
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: tempDir,
		},
	})
	celebPath := filepath.Join(tempDir, "celebrations.html")
	tmplContent := []byte(
		"{{range .Celebrations}}{{.Title}}-{{.Message}}{{end}}",
	)
	os.WriteFile(celebPath, tmplContent, 0644)

	database.GetCelebrationsDB = func() ([]database.Celebration, error) {
		return []database.Celebration{{
			ID:      1,
			Title:   "Brady's Birthday",
			Type:    "birthday",
			Month:   8,
			Day:     30,
			Year:    0,
			Message: "Happy Birthday!",
			Enabled: true,
		}}, nil
	}

	req, err := http.NewRequest("GET", "/celebrations", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleCelebrations)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusOK)
	}
	if !strings.Contains(rr.Body.String(), "Brady&#39;s Birthday") &&
		!strings.Contains(rr.Body.String(), "Brady's Birthday") {
		t.Errorf("expected body to contain celebration title, got: %s",
			rr.Body.String())
	}
}

func TestHandleAddCelebrationWeb(t *testing.T) {
	var addedCelebration database.Celebration
	database.AddCelebrationDB = func(c database.Celebration) (int, error) {
		addedCelebration = c
		return 1, nil
	}

	form := url.Values{}
	form.Add("title", "Alice's Birthday")
	form.Add("type", "birthday")
	form.Add("month", "5")
	form.Add("day", "12")
	form.Add("year", "0")
	form.Add("message", "Happy Birthday Alice!")

	req, err := http.NewRequest(
		"POST", "/celebrations/add",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleAddCelebrationWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}
	if addedCelebration.Title != "Alice's Birthday" ||
		addedCelebration.Month != 5 || addedCelebration.Day != 12 {
		t.Errorf("unexpected added celebration: %+v", addedCelebration)
	}
}

func TestHandleEditCelebrationWeb(t *testing.T) {
	var updatedCelebration database.Celebration
	database.GetCelebrationByIDDB = func(id int) (database.Celebration, error) {
		return database.Celebration{
			ID:      1,
			Title:   "Wedding Anniversary",
			Type:    "anniversary",
			Month:   6,
			Day:     20,
			Year:    0,
			Message: "Happy Anniversary!",
			Enabled: true,
		}, nil
	}
	database.UpdateCelebrationDB = func(c database.Celebration) error {
		updatedCelebration = c
		return nil
	}

	form := url.Values{}
	form.Add("title", "10th Wedding Anniversary")
	form.Add("type", "anniversary")
	form.Add("month", "6")
	form.Add("day", "20")
	form.Add("year", "2026")
	form.Add("message", "Cheers to 10 years!")

	req, err := http.NewRequest(
		"POST", "/celebrations/edit/1",
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleEditCelebrationWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}
	if updatedCelebration.Title != "10th Wedding Anniversary" ||
		updatedCelebration.Year != 2026 {
		t.Errorf("unexpected updated celebration: %+v", updatedCelebration)
	}
}

func TestHandleToggleCelebrationWeb(t *testing.T) {
	var toggledState bool
	database.GetCelebrationByIDDB = func(id int) (database.Celebration, error) {
		return database.Celebration{
			ID:      1,
			Title:   "Test Celebration",
			Enabled: true,
		}, nil
	}
	database.UpdateCelebrationDB = func(c database.Celebration) error {
		toggledState = c.Enabled
		return nil
	}

	req, err := http.NewRequest("POST", "/celebrations/toggle/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleToggleCelebrationWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}
	if toggledState != false {
		t.Errorf("expected Enabled to toggle to false, got %v", toggledState)
	}
}

func TestHandleDeleteCelebrationWeb(t *testing.T) {
	var deletedID int
	database.DeleteCelebrationDB = func(id int) error {
		deletedID = id
		return nil
	}

	req, err := http.NewRequest("POST", "/celebrations/delete/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleDeleteCelebrationWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}
	if deletedID != 1 {
		t.Errorf("expected deleted ID 1, got %d", deletedID)
	}
}

func TestHandleTriggerCelebrationWeb(t *testing.T) {
	database.GetCelebrationByIDDB = func(id int) (database.Celebration, error) {
		return database.Celebration{
			ID:      1,
			Title:   "Preview Test",
			Message: "Preview!",
			Type:    "birthday",
		}, nil
	}

	req, err := http.NewRequest("POST", "/celebrations/trigger/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(handleTriggerCelebrationWeb)
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusFound {
		t.Errorf("handler returned wrong status code: got %v want %v",
			status, http.StatusFound)
	}
}

func TestFormatCelebrationDateAndType(t *testing.T) {
	d1 := formatCelebrationDate(8, 30, 0)
	if d1 != "Every Aug 30" {
		t.Errorf("formatCelebrationDate(8, 30, 0) = %s, want Every Aug 30", d1)
	}

	d2 := formatCelebrationDate(8, 30, 2026)
	if d2 != "Aug 30, 2026" {
		t.Errorf("formatCelebrationDate(8, 30, 2026) = %s, want Aug 30, 2026", d2)
	}

	t1 := formatCelebrationType("birthday")
	if !strings.Contains(t1, "Birthday") {
		t.Errorf("formatCelebrationType(birthday) = %s", t1)
	}

	t2 := formatCelebrationType("anniversary")
	if !strings.Contains(t2, "Anniversary") {
		t.Errorf("formatCelebrationType(anniversary) = %s", t2)
	}

	t3 := formatCelebrationType("party")
	if !strings.Contains(t3, "Party") {
		t.Errorf("formatCelebrationType(party) = %s", t3)
	}

	t4 := formatCelebrationType("graduation")
	if !strings.Contains(t4, "Graduation") {
		t.Errorf("formatCelebrationType(graduation) = %s", t4)
	}

	t5 := formatCelebrationType("school")
	if !strings.Contains(t5, "School") {
		t.Errorf("formatCelebrationType(school) = %s", t5)
	}

	t6 := formatCelebrationType("christmas_eve")
	if !strings.Contains(t6, "Christmas Eve") {
		t.Errorf("formatCelebrationType(christmas_eve) = %s", t6)
	}

	t7 := formatCelebrationType("april_fools")
	if !strings.Contains(t7, "April Fools") {
		t.Errorf("formatCelebrationType(april_fools) = %s", t7)
	}
}

func TestHandleToggleAndTriggerHolidayWeb(t *testing.T) {
	origGet := database.GetStorageValue
	origSet := database.SetStorageValue
	defer func() {
		database.GetStorageValue = origGet
		database.SetStorageValue = origSet
	}()

	store := map[string]string{}
	database.GetStorageValue = func(key string) (string, error) {
		v, ok := store[key]
		if !ok {
			return "", fmt.Errorf("not found")
		}
		return v, nil
	}
	database.SetStorageValue = func(key, value string) error {
		store[key] = value
		return nil
	}

	req, err := http.NewRequest("POST", "/celebrations/holidays/toggle/halloween", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	http.HandlerFunc(handleToggleHolidayWeb).ServeHTTP(rr, req)
	if rr.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect, got %d", rr.Code)
	}
	if store["holiday_enabled_halloween"] != "false" {
		t.Errorf("expected halloween disabled, got %q", store["holiday_enabled_halloween"])
	}

	reqTrig, err := http.NewRequest("POST", "/celebrations/holidays/trigger/halloween", nil)
	if err != nil {
		t.Fatal(err)
	}
	rrTrig := httptest.NewRecorder()
	http.HandlerFunc(handleTriggerHolidayWeb).ServeHTTP(rrTrig, reqTrig)
	if rrTrig.Code != http.StatusFound {
		t.Fatalf("expected 302 redirect on trigger, got %d", rrTrig.Code)
	}

	req404, _ := http.NewRequest("POST", "/celebrations/holidays/toggle/unknown", nil)
	rr404 := httptest.NewRecorder()
	http.HandlerFunc(handleToggleHolidayWeb).ServeHTTP(rr404, req404)
	if rr404.Code != http.StatusNotFound {
		t.Errorf("expected 404 for unknown holiday, got %d", rr404.Code)
	}
}

func TestHandleEditLedgerAccount(t *testing.T) {
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
	})

	origGet := ledger.GetAccountByID
	origUpdate := ledger.UpdateAccount
	defer func() {
		ledger.GetAccountByID = origGet
		ledger.UpdateAccount = origUpdate
	}()

	ledger.GetAccountByID = func(id int) (ledger.Account, error) {
		if id == 1 {
			return ledger.Account{
				ID: 1, Name: "Test Account", InitialBalance: 100,
				CurrentBalance: 150,
			}, nil
		}
		return ledger.Account{}, errors.New("not found")
	}

	var updatedAcc ledger.Account
	ledger.UpdateAccount = func(account ledger.Account) error {
		updatedAcc = account
		return nil
	}

	// Test GET request
	req, err := http.NewRequest("GET", "/ledger/edit-account/1", nil)
	if err != nil {
		t.Fatal(err)
	}
	rr := httptest.NewRecorder()
	handleEditLedgerAccount(rr, req)
	if rr.Code != http.StatusOK {
		t.Errorf("GET /ledger/edit-account/1 returned %v, want 200", rr.Code)
	}

	// Test POST update
	form := url.Values{}
	form.Set("name", "Updated Account")
	form.Set("initial_balance", "200")
	form.Set("current_balance", "250")

	postReq, err := http.NewRequest(
		"POST", "/ledger/edit-account/1", strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatal(err)
	}
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postRR := httptest.NewRecorder()
	handleEditLedgerAccount(postRR, postReq)
	if postRR.Code != http.StatusFound {
		t.Errorf("POST returned %v, want 302", postRR.Code)
	}
	if updatedAcc.Name != "Updated Account" || updatedAcc.InitialBalance != 200 {
		t.Errorf("unexpected updated account: %+v", updatedAcc)
	}

	// Test invalid ID
	badReq, _ := http.NewRequest("GET", "/ledger/edit-account/invalid", nil)
	badRR := httptest.NewRecorder()
	handleEditLedgerAccount(badRR, badReq)
	if badRR.Code != http.StatusBadRequest {
		t.Errorf("bad ID returned %v, want 400", badRR.Code)
	}
}

func TestHandleDeleteLedgerAccount(t *testing.T) {
	origDelete := database.DeleteAccountDB
	defer func() { database.DeleteAccountDB = origDelete }()

	deletedID := 0
	database.DeleteAccountDB = func(id int) error {
		deletedID = id
		return nil
	}

	// GET method not allowed
	reqGet, _ := http.NewRequest("GET", "/ledger/delete-account/1", nil)
	rrGet := httptest.NewRecorder()
	handleDeleteLedgerAccount(rrGet, reqGet)
	if rrGet.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET returned %v, want 405", rrGet.Code)
	}

	// POST delete
	reqPost, _ := http.NewRequest("POST", "/ledger/delete-account/1", nil)
	rrPost := httptest.NewRecorder()
	handleDeleteLedgerAccount(rrPost, reqPost)
	if rrPost.Code != http.StatusFound {
		t.Errorf("POST returned %v, want 302", rrPost.Code)
	}
	if deletedID != 1 {
		t.Errorf("expected deletedID 1, got %d", deletedID)
	}
}

func TestHandleShoppingItemActions(t *testing.T) {
	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
		Shopping: config.ShoppingConfig{
			Store: []config.StoreConfig{
				{Name: "Costco"},
			},
		},
	})

	origGet := shopping.GetShoppingItemByID
	origUpdate := shopping.UpdateItem
	origDelete := shopping.DeleteItem
	defer func() {
		shopping.GetShoppingItemByID = origGet
		shopping.UpdateItem = origUpdate
		shopping.DeleteItem = origDelete
	}()

	shopping.GetShoppingItemByID = func(
		id int,
	) (database.ShoppingItem, error) {
		if id == 1 {
			return database.ShoppingItem{
				ID:       1,
				StoreID:  1,
				Name:     "Milk",
				Quantity: 2,
				Checked:  false,
			}, nil
		}
		return database.ShoppingItem{}, errors.New("not found")
	}

	var updatedItem database.ShoppingItem
	shopping.UpdateItem = func(item database.ShoppingItem) error {
		updatedItem = item
		return nil
	}
	deletedItemID := 0
	shopping.DeleteItem = func(id int) error {
		deletedItemID = id
		return nil
	}

	// Test GET edit item
	reqEditGet, _ := http.NewRequest("GET", "/shopping/edit-item/1", nil)
	rrEditGet := httptest.NewRecorder()
	handleEditShoppingItem(rrEditGet, reqEditGet)
	if rrEditGet.Code != http.StatusOK {
		t.Errorf("GET edit-item returned %v, want 200", rrEditGet.Code)
	}

	// Test POST edit item
	form := url.Values{}
	form.Set("name", "Organic Milk")
	form.Set("quantity", "3")
	form.Set("store_id", "1")
	form.Set("checked", "on")

	reqEditPost, _ := http.NewRequest(
		"POST", "/shopping/edit-item/1", strings.NewReader(form.Encode()),
	)
	reqEditPost.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rrEditPost := httptest.NewRecorder()
	handleEditShoppingItem(rrEditPost, reqEditPost)
	if rrEditPost.Code != http.StatusFound {
		t.Errorf("POST edit-item returned %v, want 302", rrEditPost.Code)
	}
	if updatedItem.Name != "Organic Milk" || updatedItem.Quantity != 3 ||
		!updatedItem.Checked {
		t.Errorf("unexpected updatedItem: %+v", updatedItem)
	}

	// Test Toggle checked
	reqToggle, _ := http.NewRequest("POST", "/shopping/toggle-checked/1", nil)
	rrToggle := httptest.NewRecorder()
	handleToggleShoppingItemChecked(rrToggle, reqToggle)
	if rrToggle.Code != http.StatusFound {
		t.Errorf("POST toggle-checked returned %v, want 302", rrToggle.Code)
	}

	// Test Delete item
	reqDel, _ := http.NewRequest("POST", "/shopping/delete-item/1", nil)
	rrDel := httptest.NewRecorder()
	handleDeleteShoppingItem(rrDel, reqDel)
	if rrDel.Code != http.StatusFound {
		t.Errorf("POST delete-item returned %v, want 302", rrDel.Code)
	}
	if deletedItemID != 1 {
		t.Errorf("expected deletedItemID 1, got %d", deletedItemID)
	}
}

func TestHandleReminderWebActions(t *testing.T) {
	origAck := database.SetReminderAcknowledgedDB
	origGet := database.GetReminderByIDDB
	origUpdate := database.UpdateReminderDB
	origDel := database.DeleteReminderDB
	defer func() {
		database.SetReminderAcknowledgedDB = origAck
		database.GetReminderByIDDB = origGet
		database.UpdateReminderDB = origUpdate
		database.DeleteReminderDB = origDel
	}()

	ackID := 0
	database.SetReminderAcknowledgedDB = func(
		id int, ack bool, ackAt time.Time,
	) error {
		ackID = id
		return nil
	}

	database.GetReminderByIDDB = func(id int) (database.Reminder, error) {
		return database.Reminder{ID: 1, Title: "Test Reminder", Enabled: true}, nil
	}
	var updatedRem database.Reminder
	database.UpdateReminderDB = func(r database.Reminder) error {
		updatedRem = r
		return nil
	}
	delID := 0
	database.DeleteReminderDB = func(id int) error {
		delID = id
		return nil
	}

	// Test Acknowledge
	reqAck, _ := http.NewRequest("POST", "/reminders/acknowledge/1", nil)
	rrAck := httptest.NewRecorder()
	handleAcknowledgeReminderWeb(rrAck, reqAck)
	if rrAck.Code != http.StatusFound || ackID != 1 {
		t.Errorf("acknowledge failed: code=%d, ackID=%d", rrAck.Code, ackID)
	}

	// Test Toggle
	reqToggle, _ := http.NewRequest("POST", "/reminders/toggle/1", nil)
	rrToggle := httptest.NewRecorder()
	handleToggleReminderWeb(rrToggle, reqToggle)
	if rrToggle.Code != http.StatusFound || updatedRem.Enabled != false {
		t.Errorf("toggle failed: code=%d, enabled=%v", rrToggle.Code, updatedRem.Enabled)
	}

	// Test Delete
	reqDel, _ := http.NewRequest("POST", "/reminders/delete/1", nil)
	rrDel := httptest.NewRecorder()
	handleDeleteReminderWeb(rrDel, reqDel)
	if rrDel.Code != http.StatusFound || delID != 1 {
		t.Errorf("delete reminder failed: code=%d, delID=%d", rrDel.Code, delID)
	}
}

func TestHandleDeleteBackupWeb(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "backuptest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDir)

	config.SetMockConfig(config.Config{
		Database: config.DatabaseConfig{
			BackupDirectory: tempDir,
		},
	})

	testFile := filepath.Join(tempDir, "homehub_backup_test.zip")
	if err := os.WriteFile(testFile, []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	form := url.Values{}
	form.Set("filename", "homehub_backup_test.zip")
	req, _ := http.NewRequest(
		"POST", "/backups/delete", strings.NewReader(form.Encode()),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rr := httptest.NewRecorder()
	handleDeleteBackup(rr, req)
	if rr.Code != http.StatusSeeOther {
		t.Errorf("delete backup returned %v, want 303", rr.Code)
	}
	if _, err := os.Stat(testFile); !os.IsNotExist(err) {
		t.Errorf("expected backup file to be deleted")
	}
}

func TestPhotoServing_ThumbnailAndFullsize(t *testing.T) {
	tempDir := t.TempDir()
	config.SetMockConfig(config.Config{
		LocalPhotos: config.LocalPhotosConfig{
			Directory: tempDir,
		},
	})

	// Create a valid JPEG file
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for x := 0; x < 100; x++ {
		for y := 0; y < 100; y++ {
			img.Set(x, y, color.RGBA{R: 200, G: 100, B: 50, A: 255})
		}
	}
	imgPath := filepath.Join(tempDir, "photo.jpg")
	f, err := os.Create(imgPath)
	if err != nil {
		t.Fatalf("failed to create image file: %v", err)
	}
	_ = jpeg.Encode(f, img, nil)
	f.Close()

	// 1. Valid thumbnail request
	reqThumb, _ := http.NewRequest("GET", "/photos/thumbnail/photo.jpg", nil)
	rrThumb := httptest.NewRecorder()
	handlePhotoThumbnail(rrThumb, reqThumb)
	if rrThumb.Code != http.StatusOK {
		t.Errorf("expected 200 OK for thumbnail, got %d", rrThumb.Code)
	}
	if ct := rrThumb.Header().Get("Content-Type"); ct != "image/jpeg" {
		t.Errorf("expected Content-Type image/jpeg, got %s", ct)
	}

	// 2. Non-existent thumbnail
	reqMissing, _ := http.NewRequest("GET", "/photos/thumbnail/missing.jpg", nil)
	rrMissing := httptest.NewRecorder()
	handlePhotoThumbnail(rrMissing, reqMissing)
	if rrMissing.Code != http.StatusInternalServerError {
		t.Errorf("expected 500 for missing photo thumbnail, got %d", rrMissing.Code)
	}

	// 3. Valid fullsize request
	reqFull, _ := http.NewRequest("GET", "/photos/fullsize/photo.jpg", nil)
	rrFull := httptest.NewRecorder()
	handlePhotoFullsize(rrFull, reqFull)
	if rrFull.Code != http.StatusOK {
		t.Errorf("expected 200 OK for fullsize, got %d", rrFull.Code)
	}
}

func TestLoggingMiddleware(t *testing.T) {
	called := false
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	wrapped := loggingMiddleware(handler)
	req, _ := http.NewRequest("GET", "/api/test", nil)
	rr := httptest.NewRecorder()
	wrapped.ServeHTTP(rr, req)

	if !called {
		t.Error("expected inner handler to be called")
	}
	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 OK, got %d", rr.Code)
	}
}

func TestHandleIndexAwayState(t *testing.T) {
	defer dpms.ResetState()
	dpms.ResetState()

	config.SetMockConfig(config.Config{
		App: config.AppConfig{
			WebTemplatesDirectory: "web_templates",
		},
	})

	t.Run("Home state renders Away for now button", func(t *testing.T) {
		dpms.InitAwayMode(false)
		dpms.InitDisplayState(true)

		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		handleIndex(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rr.Code)
		}
		body := rr.Body.String()
		if !strings.Contains(body, "Away for now") {
			t.Errorf("expected dashboard to contain 'Away for now'")
		}
		if !strings.Contains(body, `name="away" value="true"`) {
			t.Errorf("expected hidden input away=true in home state")
		}
		infoIdx := strings.Index(body, `<div class="info-card">`)
		awayIdx := strings.Index(body, `<div class="away-card`)
		sysIdx := strings.Index(
			body, `<div class="system-controls-card">`,
		)
		if infoIdx == -1 || awayIdx == -1 || sysIdx == -1 {
			t.Fatalf(
				"expected info, away, and system controls cards, got %d/%d/%d",
				infoIdx, awayIdx, sysIdx,
			)
		}
		if !(infoIdx < awayIdx && awayIdx < sysIdx) {
			t.Errorf(
				"expected away card between info (%d) and system (%d), got %d",
				infoIdx, sysIdx, awayIdx,
			)
		}
	})

	t.Run("Away state renders Back Home button", func(t *testing.T) {
		dpms.InitAwayMode(true)
		dpms.InitDisplayState(false)

		req, _ := http.NewRequest("GET", "/", nil)
		rr := httptest.NewRecorder()
		handleIndex(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rr.Code)
		}
		body := rr.Body.String()
		if !strings.Contains(body, "Back Home") {
			t.Errorf("expected dashboard to contain 'Back Home'")
		}
		if !strings.Contains(body, `name="away" value="false"`) {
			t.Errorf("expected hidden input away=false in away state")
		}
	})
}

func TestHandleAppAway(t *testing.T) {
	defer dpms.ResetState()

	t.Run("GET /app/away returns current status", func(t *testing.T) {
		dpms.ResetState()
		dpms.InitAwayMode(true)
		dpms.InitDisplayState(false)

		req, _ := http.NewRequest("GET", "/app/away", nil)
		rr := httptest.NewRecorder()
		handleAppAway(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("expected 200 OK, got %d", rr.Code)
		}
		var resp struct {
			Away      bool   `json:"away"`
			DisplayOn bool   `json:"display_on"`
			Status    string `json:"status"`
		}
		if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
			t.Fatalf("failed to decode JSON: %v", err)
		}
		if !resp.Away || resp.DisplayOn || resp.Status != "away" {
			t.Errorf("unexpected response: %+v", resp)
		}
	})

	t.Run(
		"POST /app/away form submission persists and redirects",
		func(t *testing.T) {
			dpms.ResetState()
			_, cleanup, err := database.NewTestDB()
			if err != nil {
				t.Fatalf("NewTestDB failed: %v", err)
			}
			defer cleanup()

			form := url.Values{}
			form.Set("away", "true")
			req, _ := http.NewRequest(
				"POST", "/app/away", strings.NewReader(form.Encode()),
			)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rr := httptest.NewRecorder()
			handleAppAway(rr, req)

			if rr.Code != http.StatusSeeOther {
				t.Fatalf("expected 303 See Other, got %d", rr.Code)
			}
			if loc := rr.Header().Get("Location"); loc != "/" {
				t.Errorf("expected redirect to '/', got %q", loc)
			}
			if !dpms.IsAway() {
				t.Error("expected dpms.IsAway() to be true")
			}
			if dpms.IsDisplayOn() {
				t.Error("expected dpms.IsDisplayOn() to be false")
			}
			persisted, err := database.GetAwayMode()
			if err != nil || !persisted {
				t.Errorf("expected persisted away=true, got %v, err=%v",
					persisted, err)
			}

			// Mark back home via form.
			form.Set("away", "false")
			req2, _ := http.NewRequest(
				"POST", "/app/away", strings.NewReader(form.Encode()),
			)
			req2.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rr2 := httptest.NewRecorder()
			handleAppAway(rr2, req2)

			if rr2.Code != http.StatusSeeOther {
				t.Fatalf("expected 303 See Other, got %d", rr2.Code)
			}
			if dpms.IsAway() {
				t.Error("expected dpms.IsAway() to be false")
			}
			if !dpms.IsDisplayOn() {
				t.Error("expected dpms.IsDisplayOn() to be true")
			}
			persisted, err = database.GetAwayMode()
			if err != nil || persisted {
				t.Errorf("expected persisted away=false, got %v, err=%v",
					persisted, err)
			}
		})

	t.Run(
		"POST /app/away JSON payload persists and returns JSON",
		func(t *testing.T) {
			dpms.ResetState()
			_, cleanup, err := database.NewTestDB()
			if err != nil {
				t.Fatalf("NewTestDB failed: %v", err)
			}
			defer cleanup()

			req, _ := http.NewRequest(
				"POST", "/app/away", strings.NewReader(`{"away":true}`),
			)
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()
			handleAppAway(rr, req)

			if rr.Code != http.StatusOK {
				t.Fatalf("expected 200 OK, got %d", rr.Code)
			}
			var resp struct {
				Away      bool   `json:"away"`
				DisplayOn bool   `json:"display_on"`
				Status    string `json:"status"`
			}
			if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
				t.Fatalf("failed to decode JSON: %v", err)
			}
			if !resp.Away || resp.DisplayOn || resp.Status != "away" {
				t.Errorf("unexpected response: %+v", resp)
			}

			req2, _ := http.NewRequest(
				"POST", "/app/away", strings.NewReader(`{"away":false}`),
			)
			req2.Header.Set("Content-Type", "application/json")
			rr2 := httptest.NewRecorder()
			handleAppAway(rr2, req2)

			if rr2.Code != http.StatusOK {
				t.Fatalf("expected 200 OK, got %d", rr2.Code)
			}
			if dpms.IsAway() || !dpms.IsDisplayOn() {
				t.Errorf("expected home state after JSON false toggle")
			}
		})

	t.Run("Invalid payloads return 400 Bad Request", func(t *testing.T) {
		dpms.ResetState()

		form := url.Values{}
		form.Set("away", "maybe")
		req, _ := http.NewRequest(
			"POST", "/app/away", strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rr := httptest.NewRecorder()
		handleAppAway(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for invalid form value, got %d", rr.Code)
		}

		reqEmpty, _ := http.NewRequest("POST", "/app/away", strings.NewReader(""))
		reqEmpty.Header.Set(
			"Content-Type", "application/x-www-form-urlencoded",
		)
		rrEmpty := httptest.NewRecorder()
		handleAppAway(rrEmpty, reqEmpty)
		if rrEmpty.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for missing away value, got %d",
				rrEmpty.Code)
		}

		reqJSON, _ := http.NewRequest(
			"POST", "/app/away", strings.NewReader(`{}`),
		)
		reqJSON.Header.Set("Content-Type", "application/json")
		rrJSON := httptest.NewRecorder()
		handleAppAway(rrJSON, reqJSON)
		if rrJSON.Code != http.StatusBadRequest {
			t.Errorf("expected 400 for missing JSON away field, got %d",
				rrJSON.Code)
		}
	})

	t.Run(
		"Persistence error returns 500 without flipping state",
		func(t *testing.T) {
			dpms.ResetState()
			origSetAway := database.SetAwayMode
			defer func() { database.SetAwayMode = origSetAway }()

			database.SetAwayMode = func(away bool) error {
				return errors.New("db write error")
			}

			form := url.Values{}
			form.Set("away", "true")
			req, _ := http.NewRequest(
				"POST", "/app/away", strings.NewReader(form.Encode()),
			)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			rr := httptest.NewRecorder()
			handleAppAway(rr, req)

			if rr.Code != http.StatusInternalServerError {
				t.Errorf("expected 500 Internal Server Error, got %d", rr.Code)
			}
			if dpms.IsAway() {
				t.Error("expected dpms.IsAway() to remain false on DB error")
			}
		})

	t.Run("Unsupported method returns 405", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/app/away", nil)
		rr := httptest.NewRecorder()
		handleAppAway(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("expected 405 Method Not Allowed, got %d", rr.Code)
		}
	})
}

func TestHandleRemindersEmbeddedAndFallbackTemplates(t *testing.T) {
	origGetAll := database.GetRemindersDB
	origGetByID := database.GetReminderByIDDB
	defer func() {
		database.GetRemindersDB = origGetAll
		database.GetReminderByIDDB = origGetByID
	}()

	sample := database.Reminder{
		ID:       42,
		Title:    "Give dogs dinner",
		Subtitle: "Daisy: 3 3/4 cups",
		Time:     "18:00",
		Days:     "Mon,Tue,Thu",
		Enabled:  true,
	}
	database.GetRemindersDB = func() ([]database.Reminder, error) {
		return []database.Reminder{sample}, nil
	}
	database.GetReminderByIDDB = func(id int) (database.Reminder, error) {
		return sample, nil
	}

	t.Run("Default production path uses embedded templates", func(t *testing.T) {
		restore := config.SetMockConfig(config.Config{
			App: config.AppConfig{
				WebTemplatesDirectory: "/usr/share/homehub/web_templates",
			},
		})
		defer restore()

		req, _ := http.NewRequest("GET", "/reminders", nil)
		rr := httptest.NewRecorder()
		handleReminders(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("GET /reminders got %d, want 200", rr.Code)
		}
		body := rr.Body.String()
		if !strings.Contains(body, `/reminders/edit/42`) {
			t.Errorf("expected edit link in /reminders output, got: %s", body)
		}

		editReq, _ := http.NewRequest("GET", "/reminders/edit/42", nil)
		editRR := httptest.NewRecorder()
		handleEditReminderWeb(editRR, editReq)
		if editRR.Code != http.StatusOK {
			t.Fatalf("GET /reminders/edit/42 got %d, want 200", editRR.Code)
		}
		editBody := editRR.Body.String()
		if !strings.Contains(
			editBody, `<option value="Mon,Tue,Thu" selected>Mon,Tue,Thu</option>`,
		) {
			t.Errorf("expected custom Days option in edit form: %s", editBody)
		}
	})

	t.Run("Broken custom template falls back without truncating", func(t *testing.T) {
		tempDir := t.TempDir()
		broken := `<div>{{range .Reminders}}{{.Title}}{{if .UnknownField}}x{{end}}<a href="/reminders/edit/{{.ID}}">Edit</a>{{end}}</div>`
		if err := os.WriteFile(
			filepath.Join(tempDir, "reminders.html"), []byte(broken), 0644,
		); err != nil {
			t.Fatal(err)
		}
		restore := config.SetMockConfig(config.Config{
			App: config.AppConfig{
				WebTemplatesDirectory: tempDir,
			},
		})
		defer restore()

		req, _ := http.NewRequest("GET", "/reminders", nil)
		rr := httptest.NewRecorder()
		handleReminders(rr, req)
		if rr.Code != http.StatusOK {
			t.Fatalf("expected fallback 200 OK, got %d", rr.Code)
		}
		body := rr.Body.String()
		if !strings.Contains(body, `/reminders/edit/42`) {
			t.Errorf(
				"expected fallback embedded template with edit link, got: %s",
				body,
			)
		}
	})
}
