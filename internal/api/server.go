package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"zoom-scheduler/internal/logger"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Server represents the API server
type Server struct {
	client *mongo.Client
	db     *mongo.Database
}

// ClassSchedule represents the MongoDB class document
type ClassSchedule struct {
	ID        string    `bson:"_id,omitempty" json:"_id,omitempty"`
	Day       string    `bson:"day" json:"day"`
	Time      string    `bson:"time" json:"time"`
	Subject   string    `bson:"subject" json:"subject"`
	Link      string    `bson:"link" json:"link"`
	IsEnabled bool      `bson:"isEnabled" json:"isEnabled"`
	Duration  int       `bson:"duration,omitempty" json:"duration,omitempty"`
	CreatedAt time.Time `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt time.Time `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

// ZoomConfig represents the MongoDB zoom config document
type ZoomConfig struct {
	ID           string                 `bson:"_id,omitempty" json:"_id,omitempty"`
	Enabled      bool                   `bson:"enabled" json:"enabled"`
	ClientID     string                 `bson:"clientId" json:"clientId"`
	ClientSecret string                 `bson:"clientSecret" json:"clientSecret"`
	AccountID    string                 `bson:"accountId" json:"accountId"`
	UserID       string                 `bson:"userId,omitempty" json:"userId,omitempty"`
	AccessToken  string                 `bson:"accessToken,omitempty" json:"accessToken,omitempty"`
	TokenExpiry  string                 `bson:"tokenExpiry,omitempty" json:"tokenExpiry,omitempty"`
	OAuthTokens  map[string]interface{} `bson:"oauthTokens,omitempty" json:"oauthTokens,omitempty"`
	CreatedAt    time.Time              `bson:"createdAt,omitempty" json:"createdAt,omitempty"`
	UpdatedAt    time.Time              `bson:"updatedAt,omitempty" json:"updatedAt,omitempty"`
}

// NewServer creates a new API server
func NewServer() (*Server, error) {
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	client, err := mongo.Connect(context.TODO(), options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Ping the database to verify connection
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	db := client.Database("zoomlogger")

	return &Server{
		client: client,
		db:     db,
	}, nil
}

// GetClasses retrieves all classes from MongoDB
func (s *Server) GetClasses() ([]ClassSchedule, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := s.db.Collection("classes").Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to find classes: %w", err)
	}
	defer cursor.Close(ctx)

	var classes []ClassSchedule
	if err = cursor.All(ctx, &classes); err != nil {
		return nil, fmt.Errorf("failed to decode classes: %w", err)
	}

	return classes, nil
}

// GetZoomConfig retrieves zoom config from MongoDB
func (s *Server) GetZoomConfig() (*ZoomConfig, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var config ZoomConfig
	err := s.db.Collection("zoom_config").FindOne(ctx, bson.M{}).Decode(&config)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil // No config found
		}
		return nil, fmt.Errorf("failed to find zoom config: %w", err)
	}

	return &config, nil
}

// UpdateZoomTokens updates the OAuth tokens in MongoDB
func (s *Server) UpdateZoomTokens(tokens map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"oauthTokens": tokens,
			"updatedAt":   time.Now(),
		},
	}

	_, err := s.db.Collection("zoom_config").UpdateOne(ctx, bson.M{}, update)
	if err != nil {
		return fmt.Errorf("failed to update zoom tokens: %w", err)
	}

	return nil
}

// StartServer starts the HTTP API server
func (s *Server) StartServer(port string) {
	http.HandleFunc("/api/classes", s.handleClasses)
	http.HandleFunc("/api/zoom-config", s.handleZoomConfig)
	http.HandleFunc("/api/zoom-tokens", s.handleZoomTokens)

	logger.Info("Starting API server on port %s", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		logger.Error("Server error: %v", err)
	}
}

func (s *Server) handleClasses(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	classes, err := s.GetClasses()
	if err != nil {
		logger.Verbose("Error getting classes: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(classes)
}

func (s *Server) handleZoomConfig(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	config, err := s.GetZoomConfig()
	if err != nil {
		logger.Verbose("Error getting zoom config: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(config)
}

func (s *Server) handleZoomTokens(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var tokens map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&tokens); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if err := s.UpdateZoomTokens(tokens); err != nil {
		logger.Verbose("Error updating zoom tokens: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

// Close closes the MongoDB connection
func (s *Server) Close() error {
	return s.client.Disconnect(context.TODO())
}
