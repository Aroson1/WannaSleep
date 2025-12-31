package mongodb

import (
	"context"
	"fmt"
	"os"
	"sync"
	"time"

	"zoom-scheduler/internal/config"
	"zoom-scheduler/internal/logger"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Client represents a MongoDB client
type Client struct {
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

// RequestQueue represents a queued request in MongoDB
type RequestQueue struct {
	ID          string    `bson:"_id,omitempty" json:"_id,omitempty"`
	RequestType string    `bson:"requestType" json:"requestType"` // "close_zoom_windows" or "join_current_class"
	Status      string    `bson:"status" json:"status"`           // "pending", "processing", "completed", "failed"
	CreatedAt   time.Time `bson:"createdAt" json:"createdAt"`
	ProcessedAt time.Time `bson:"processedAt,omitempty" json:"processedAt,omitempty"`
	ErrorMsg    string    `bson:"errorMsg,omitempty" json:"errorMsg,omitempty"`
}

// NewClient creates a new MongoDB client
func NewClient() (*Client, error) {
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
	logger.Verbose("Connected to MongoDB successfully")

	return &Client{
		client: client,
		db:     db,
	}, nil
}

// GetClasses retrieves all classes from MongoDB
func (c *Client) GetClasses() ([]config.ClassSchedule, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := c.db.Collection("classes").Find(ctx, bson.M{})
	if err != nil {
		return nil, fmt.Errorf("failed to find classes: %w", err)
	}
	defer cursor.Close(ctx)

	var mongoClasses []ClassSchedule
	if err = cursor.All(ctx, &mongoClasses); err != nil {
		return nil, fmt.Errorf("failed to decode classes: %w", err)
	}

	// Convert MongoDB classes to config classes
	var classes []config.ClassSchedule
	for _, cls := range mongoClasses {
		classes = append(classes, config.ClassSchedule{
			Day:       cls.Day,
			Time:      cls.Time,
			Subject:   cls.Subject,
			Link:      cls.Link,
			IsEnabled: cls.IsEnabled,
		})
	}

	return classes, nil
}

// GetZoomConfig retrieves zoom config from MongoDB
func (c *Client) GetZoomConfig() (*config.ZoomAPIConfig, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var mongoConfig ZoomConfig
	err := c.db.Collection("zoom_config").FindOne(ctx, bson.M{}).Decode(&mongoConfig)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return &config.ZoomAPIConfig{
				Enabled:      false,
				ClientID:     "",
				ClientSecret: "",
				AccountID:    "",
			}, nil // Return default config if none found
		}
		return nil, fmt.Errorf("failed to find zoom config: %w", err)
	}

	// Convert MongoDB config to internal config
	configData := &config.ZoomAPIConfig{
		Enabled:      mongoConfig.Enabled,
		ClientID:     mongoConfig.ClientID,
		ClientSecret: mongoConfig.ClientSecret,
		AccountID:    mongoConfig.AccountID,
		UserID:       mongoConfig.UserID,
		AccessToken:  mongoConfig.AccessToken,
		TokenExpiry:  mongoConfig.TokenExpiry,
		OAuthTokens:  mongoConfig.OAuthTokens,
	}

	return configData, nil
}

// UpdateZoomTokens updates the OAuth tokens in MongoDB
func (c *Client) UpdateZoomTokens(tokens map[string]interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"oauthTokens": tokens,
			"updatedAt":   time.Now(),
		},
	}

	_, err := c.db.Collection("zoom_config").UpdateOne(ctx, bson.M{}, update)
	if err != nil {
		return fmt.Errorf("failed to update zoom tokens: %w", err)
	}

	return nil
}

// LoadConfig loads configuration from MongoDB, falling back to JSON if MongoDB is unavailable
func (c *Client) LoadConfig() config.Config {
	return c.LoadConfigForDevice("")
}

// LoadConfigForDevice loads configuration for a specific device ID
func (c *Client) LoadConfigForDevice(deviceID string) config.Config {
	// Try to load from MongoDB first
	classes, err := c.GetClassesForDevice(deviceID)
	if err != nil {
		logger.Verbose("Failed to load classes from MongoDB: %v", err)
		// Fall back to JSON config
		return config.LoadConfig()
	}

	zoomConfig, err := c.GetZoomConfigForDevice(deviceID)
	if err != nil {
		logger.Verbose("Failed to load zoom config from MongoDB: %v", err)
		// Fall back to JSON config
		return config.LoadConfig()
	}

	// Debug logging for Zoom config (only in verbose mode)
	if zoomConfig != nil && zoomConfig.ClientID != "" {
		logger.Verbose("Loaded Zoom config from MongoDB - Enabled: %v", zoomConfig.Enabled)
	}

	if len(classes) == 0 {
		logger.Verbose("No classes found in MongoDB for device, falling back to JSON")
		return config.LoadConfig()
	}

	logger.Verbose("Loaded %d classes from MongoDB", len(classes))

	// Load the default links from JSON config as fallback
	jsonConfig := config.LoadConfig()

	return config.Config{
		Classes:     classes,
		DefaultLink: jsonConfig.DefaultLink,
		QuantumLink: jsonConfig.QuantumLink,
		ZoomAPI:     *zoomConfig,
	}
}

// GetClassesForDevice retrieves classes for a specific device
func (c *Client) GetClassesForDevice(deviceID string) ([]config.ClassSchedule, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if deviceID != "" {
		// Filter by device ID or get classes without device ID (legacy)
		filter = bson.M{
			"$or": []bson.M{
				{"deviceId": deviceID},
				{"deviceId": bson.M{"$exists": false}},
			},
		}
	}

	cursor, err := c.db.Collection("classes").Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to find classes: %w", err)
	}
	defer cursor.Close(ctx)

	var mongoClasses []ClassSchedule
	if err = cursor.All(ctx, &mongoClasses); err != nil {
		return nil, fmt.Errorf("failed to decode classes: %w", err)
	}

	// Convert MongoDB classes to config classes
	var classes []config.ClassSchedule
	for _, cls := range mongoClasses {
		classes = append(classes, config.ClassSchedule{
			Day:       cls.Day,
			Time:      cls.Time,
			Subject:   cls.Subject,
			Link:      cls.Link,
			IsEnabled: cls.IsEnabled,
		})
	}

	return classes, nil
}

// GetZoomConfigForDevice retrieves zoom config for a specific device
func (c *Client) GetZoomConfigForDevice(deviceID string) (*config.ZoomAPIConfig, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{}
	if deviceID != "" {
		filter = bson.M{
			"$or": []bson.M{
				{"deviceId": deviceID},
				{"deviceId": bson.M{"$exists": false}},
			},
		}
	}

	var mongoConfig ZoomConfig
	err := c.db.Collection("zoom_config").FindOne(ctx, filter).Decode(&mongoConfig)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return &config.ZoomAPIConfig{
				Enabled:      false,
				ClientID:     "",
				ClientSecret: "",
				AccountID:    "",
			}, nil // Return default config if none found
		}
		return nil, fmt.Errorf("failed to find zoom config: %w", err)
	}

	// Convert MongoDB config to internal config
	configData := &config.ZoomAPIConfig{
		Enabled:      mongoConfig.Enabled,
		ClientID:     mongoConfig.ClientID,
		ClientSecret: mongoConfig.ClientSecret,
		AccountID:    mongoConfig.AccountID,
		UserID:       mongoConfig.UserID,
		AccessToken:  mongoConfig.AccessToken,
		TokenExpiry:  mongoConfig.TokenExpiry,
		OAuthTokens:  mongoConfig.OAuthTokens,
	}

	return configData, nil
}

// SetupDefaultTimetable uploads the default timetable to MongoDB
func (c *Client) SetupDefaultTimetable() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get default schedule from config package
	defaultConfig := config.LoadConfig()

	// Check if classes already exist
	count, err := c.db.Collection("classes").CountDocuments(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("failed to count existing classes: %w", err)
	}

	if count > 0 {
		logger.Verbose("Classes already exist in MongoDB (%d found), skipping default setup", count)
		return nil
	}

	// Convert config classes to MongoDB format and insert
	var mongoClasses []interface{}
	now := time.Now()

	for _, cls := range defaultConfig.Classes {
		mongoClass := ClassSchedule{
			Day:       cls.Day,
			Time:      cls.Time,
			Subject:   cls.Subject,
			Link:      cls.Link,
			IsEnabled: cls.IsEnabled,
			Duration:  60, // Default duration
			CreatedAt: now,
			UpdatedAt: now,
		}
		mongoClasses = append(mongoClasses, mongoClass)
	}

	if len(mongoClasses) > 0 {
		_, err = c.db.Collection("classes").InsertMany(ctx, mongoClasses)
		if err != nil {
			return fmt.Errorf("failed to insert default classes: %w", err)
		}
		logger.Verbose("Successfully uploaded %d default classes to MongoDB", len(mongoClasses))
	}

	// Setup default zoom config if it doesn't exist
	existingConfig, err := c.GetZoomConfig()
	if err != nil {
		return fmt.Errorf("failed to check existing zoom config: %w", err)
	}

	if existingConfig.ClientID == "" {
		defaultZoomConfig := ZoomConfig{
			Enabled:      defaultConfig.ZoomAPI.Enabled,
			ClientID:     defaultConfig.ZoomAPI.ClientID,
			ClientSecret: defaultConfig.ZoomAPI.ClientSecret,
			AccountID:    defaultConfig.ZoomAPI.AccountID,
			UserID:       defaultConfig.ZoomAPI.UserID,
			AccessToken:  defaultConfig.ZoomAPI.AccessToken,
			TokenExpiry:  defaultConfig.ZoomAPI.TokenExpiry,
			OAuthTokens:  defaultConfig.ZoomAPI.OAuthTokens,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		_, err = c.db.Collection("zoom_config").InsertOne(ctx, defaultZoomConfig)
		if err != nil {
			return fmt.Errorf("failed to insert default zoom config: %w", err)
		}
		logger.Verbose("Successfully uploaded default zoom config to MongoDB")
	}

	return nil
}

// SetupZoomConfig creates a default Zoom configuration in MongoDB
func (c *Client) SetupZoomConfig(clientID, clientSecret, accountID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Check if zoom config already exists
	count, err := c.db.Collection("zoom_config").CountDocuments(ctx, bson.M{})
	if err != nil {
		return fmt.Errorf("failed to count existing zoom config: %w", err)
	}

	now := time.Now()
	zoomConfig := ZoomConfig{
		Enabled:      true,
		ClientID:     clientID,
		ClientSecret: clientSecret,
		AccountID:    accountID,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if count > 0 {
		// Update existing config
		update := bson.M{
			"$set": bson.M{
				"enabled":      zoomConfig.Enabled,
				"clientId":     zoomConfig.ClientID,
				"clientSecret": zoomConfig.ClientSecret,
				"accountId":    zoomConfig.AccountID,
				"updatedAt":    now,
			},
		}

		_, err = c.db.Collection("zoom_config").UpdateOne(ctx, bson.M{}, update)
		if err != nil {
			return fmt.Errorf("failed to update zoom config: %w", err)
		}
		logger.Verbose("Updated existing Zoom configuration in MongoDB")
	} else {
		// Insert new config
		_, err = c.db.Collection("zoom_config").InsertOne(ctx, zoomConfig)
		if err != nil {
			return fmt.Errorf("failed to insert zoom config: %w", err)
		}
		logger.Verbose("Created new Zoom configuration in MongoDB")
	}

	return nil
}

// AddRequestToQueue adds a new request to the queue
func (c *Client) AddRequestToQueue(requestType string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	request := RequestQueue{
		RequestType: requestType,
		Status:      "pending",
		CreatedAt:   time.Now(),
	}

	_, err := c.db.Collection("request_queue").InsertOne(ctx, request)
	if err != nil {
		return fmt.Errorf("failed to add request to queue: %w", err)
	}

	logger.Verbose("Added request to queue: %s", requestType)
	return nil
}

// processedRequests tracks processed request IDs with automatic cleanup
type processedRequestsCache struct {
	mu       sync.RWMutex
	requests map[string]time.Time
}

var processedCache = &processedRequestsCache{
	requests: make(map[string]time.Time),
}

// cleanup removes entries older than 1 hour
func (p *processedRequestsCache) cleanup() {
	p.mu.Lock()
	defer p.mu.Unlock()
	cutoff := time.Now().Add(-1 * time.Hour)
	for id, timestamp := range p.requests {
		if timestamp.Before(cutoff) {
			delete(p.requests, id)
		}
	}
}

func (p *processedRequestsCache) isProcessed(id string) bool {
	p.mu.RLock()
	defer p.mu.RUnlock()
	_, exists := p.requests[id]
	return exists
}

func (p *processedRequestsCache) markProcessed(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.requests[id] = time.Now()
}

// GetPendingRequests retrieves all pending requests from the queue
func (c *Client) GetPendingRequests() ([]RequestQueue, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Cleanup old entries periodically
	processedCache.cleanup()

	cursor, err := c.db.Collection("request_queue").Find(ctx, bson.M{"status": "pending"})
	if err != nil {
		return nil, fmt.Errorf("failed to find pending requests: %w", err)
	}
	defer cursor.Close(ctx)

	var allRequests []RequestQueue
	if err = cursor.All(ctx, &allRequests); err != nil {
		return nil, fmt.Errorf("failed to decode pending requests: %w", err)
	}

	var newRequests []RequestQueue
	for _, request := range allRequests {
		if !processedCache.isProcessed(request.ID) {
			processedCache.markProcessed(request.ID)
			newRequests = append(newRequests, request)
		}
	}

	return newRequests, nil
}

// UpdateRequestStatus updates the status of a request in the queue
func (c *Client) UpdateRequestStatus(requestID, status string, errorMsg string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Convert string ID to ObjectId
	objectID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return fmt.Errorf("invalid request ID format: %w", err)
	}

	update := bson.M{
		"$set": bson.M{
			"status":      status,
			"processedAt": time.Now(),
		},
	}

	if errorMsg != "" {
		update["$set"].(bson.M)["errorMsg"] = errorMsg
	}

	_, err = c.db.Collection("request_queue").UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return fmt.Errorf("failed to update request status: %w", err)
	}

	return nil
}

// RemoveCompletedRequest removes a completed request from the queue
func (c *Client) RemoveCompletedRequest(requestID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Convert string ID to ObjectId
	objectID, err := primitive.ObjectIDFromHex(requestID)
	if err != nil {
		return fmt.Errorf("invalid request ID format: %w", err)
	}

	_, err = c.db.Collection("request_queue").DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to remove completed request: %w", err)
	}

	return nil
}

// Close closes the MongoDB connection
func (c *Client) Close() error {
	return c.client.Disconnect(context.TODO())
}
