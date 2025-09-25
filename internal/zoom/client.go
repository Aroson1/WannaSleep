package zoom

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client handles Zoom API interactions using OAuth2
type Client struct {
	ClientID     string
	ClientSecret string
	AccountID    string
	BaseURL      string
	AccessToken  string
	TokenExpiry  time.Time
	UserID       string
	client       *http.Client
}

// TokenResponse represents OAuth token response
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
	Scope       string `json:"scope"`
}

// UserResponse represents user profile response
type UserResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

// PresenceStatusResponse represents user presence status
type PresenceStatusResponse struct {
	Status string `json:"status"`
}

// MeetingStatus represents the current meeting status
type MeetingStatus struct {
	InMeeting   bool   `json:"in_meeting"`
	MeetingID   string `json:"meeting_id,omitempty"`
	MeetingName string `json:"meeting_name,omitempty"`
	StartTime   string `json:"start_time,omitempty"`
	Duration    int    `json:"duration,omitempty"`
}

// UserMeetingsResponse represents the API response for user meetings
type UserMeetingsResponse struct {
	Meetings []Meeting `json:"meetings"`
}

// Meeting represents a Zoom meeting
type Meeting struct {
	ID        string    `json:"id"`
	Topic     string    `json:"topic"`
	StartTime time.Time `json:"start_time"`
	Duration  int       `json:"duration"`
	Status    string    `json:"status"`
	JoinURL   string    `json:"join_url"`
}

// NewClient creates a new Zoom API client with OAuth2
func NewClient(clientID, clientSecret, accountID string) *Client {
	return &Client{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		AccountID:    accountID,
		BaseURL:      "https://api.zoom.us/v2",
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetAccessToken obtains an OAuth2 access token using account credentials
func (c *Client) GetAccessToken() error {
	tokenURL := "https://zoom.us/oauth/token"

	data := url.Values{}
	data.Set("grant_type", "account_credentials")
	data.Set("account_id", c.AccountID)

	req, err := http.NewRequest("POST", tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create token request: %w", err)
	}

	// Set Basic Auth header
	auth := base64.StdEncoding.EncodeToString([]byte(c.ClientID + ":" + c.ClientSecret))
	req.Header.Set("Authorization", "Basic "+auth)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to get access token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("token request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return fmt.Errorf("failed to decode token response: %w", err)
	}

	c.AccessToken = tokenResp.AccessToken
	c.TokenExpiry = time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)

	return nil
}

// GetUserID gets the current user's ID
func (c *Client) GetUserID() error {
	if err := c.ensureValidToken(); err != nil {
		return err
	}

	url := c.BaseURL + "/users/me"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create user request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("user request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var userResp UserResponse
	if err := json.NewDecoder(resp.Body).Decode(&userResp); err != nil {
		return fmt.Errorf("failed to decode user response: %w", err)
	}

	c.UserID = userResp.ID
	return nil
}

// ensureValidToken ensures we have a valid access token
func (c *Client) ensureValidToken() error {
	if c.AccessToken == "" || time.Now().After(c.TokenExpiry.Add(-5*time.Minute)) {
		if err := c.GetAccessToken(); err != nil {
			return err
		}
		if err := c.GetUserID(); err != nil {
			return err
		}
	}
	return nil
}

// CheckCurrentMeetingStatus checks if the user is currently in a meeting using presence status
func (c *Client) CheckCurrentMeetingStatus() (*MeetingStatus, error) {
	if err := c.ensureValidToken(); err != nil {
		return nil, err
	}

	url := fmt.Sprintf("%s/users/%s/presence_status", c.BaseURL, c.UserID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("presence status request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var presenceResp PresenceStatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&presenceResp); err != nil {
		return nil, fmt.Errorf("failed to decode presence response: %w", err)
	}

	inMeeting := presenceResp.Status == "In_A_Meeting"

	return &MeetingStatus{
		InMeeting: inMeeting,
	}, nil
}

// IsUserInMeeting is a simple wrapper that returns just the boolean status
func (c *Client) IsUserInMeeting() (bool, error) {
	status, err := c.CheckCurrentMeetingStatus()
	if err != nil {
		return false, err
	}
	return status.InMeeting, nil
}

// SaveTokens saves the current OAuth tokens and user info for persistence
func (c *Client) SaveTokens() map[string]interface{} {
	return map[string]interface{}{
		"access_token": c.AccessToken,
		"token_expiry": c.TokenExpiry.Format(time.RFC3339),
		"user_id":      c.UserID,
	}
}

// LoadTokens loads previously saved OAuth tokens and user info
func (c *Client) LoadTokens(tokens map[string]interface{}) error {
	if accessToken, ok := tokens["access_token"].(string); ok {
		c.AccessToken = accessToken
	}

	if tokenExpiryStr, ok := tokens["token_expiry"].(string); ok {
		if expiry, err := time.Parse(time.RFC3339, tokenExpiryStr); err == nil {
			c.TokenExpiry = expiry
		}
	}

	if userID, ok := tokens["user_id"].(string); ok {
		c.UserID = userID
	}

	return nil
}
