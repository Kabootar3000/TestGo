package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"

	"github.com/gin-gonic/gin"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"shopping-cart-backend/database"
	"shopping-cart-backend/models"
)

var _ = Describe("User Handlers", func() {
	var router *gin.Engine

	BeforeEach(func() {
		gin.SetMode(gin.TestMode)
		router = gin.New()
		
		// Setup routes for testing
		router.POST("/users", CreateUser)
		router.POST("/users/login", LoginUser)
		router.GET("/users", GetUsers)
	})

	Describe("CreateUser", func() {
		It("should create a new user successfully", func() {
			userData := models.CreateUserRequest{
				Username: "testuser",
				Password: "password123",
			}

			jsonData, _ := json.Marshal(userData)
			req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusCreated))
			
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response["message"]).To(Equal("User created successfully"))
			Expect(response["token"]).ToNot(BeNil())
		})

		It("should return error for duplicate username", func() {
			// First user
			userData := models.CreateUserRequest{
				Username: "duplicateuser",
				Password: "password123",
			}

			jsonData, _ := json.Marshal(userData)
			req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)
			Expect(w.Code).To(Equal(http.StatusCreated))

			// Second user with same username
			req2 := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonData))
			req2.Header.Set("Content-Type", "application/json")
			w2 := httptest.NewRecorder()

			router.ServeHTTP(w2, req2)
			Expect(w2.Code).To(Equal(http.StatusConflict))
		})
	})

	Describe("LoginUser", func() {
		It("should login successfully with correct credentials", func() {
			// First create a user
			userData := models.CreateUserRequest{
				Username: "logintestuser",
				Password: "password123",
			}

			jsonData, _ := json.Marshal(userData)
			req := httptest.NewRequest("POST", "/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)
			Expect(w.Code).To(Equal(http.StatusCreated))

			// Now try to login
			loginData := models.LoginRequest{
				Username: "logintestuser",
				Password: "password123",
			}

			loginJsonData, _ := json.Marshal(loginData)
			loginReq := httptest.NewRequest("POST", "/users/login", bytes.NewBuffer(loginJsonData))
			loginReq.Header.Set("Content-Type", "application/json")
			loginW := httptest.NewRecorder()

			router.ServeHTTP(loginW, loginReq)

			Expect(loginW.Code).To(Equal(http.StatusOK))
			
			var response map[string]interface{}
			err := json.Unmarshal(loginW.Body.Bytes(), &response)
			Expect(err).To(BeNil())
			Expect(response["message"]).To(Equal("Login successful"))
			Expect(response["token"]).ToNot(BeNil())
		})

		It("should return error for invalid credentials", func() {
			loginData := models.LoginRequest{
				Username: "nonexistentuser",
				Password: "wrongpassword",
			}

			jsonData, _ := json.Marshal(loginData)
			req := httptest.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			Expect(w.Code).To(Equal(http.StatusUnauthorized))
		})
	})
}) 