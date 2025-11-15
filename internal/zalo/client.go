package zalo

import (
	"fmt"
	"log"

	"github.com/vkhangstack/webhook-middleware/config"
	"github.com/vkhangstack/webhook-middleware/pkg/models"

	zalobot "github.com/vkhangstack/go-zalo-bot"
	"github.com/vkhangstack/go-zalo-bot/types"
)

// Client handles sending messages to Zalo
type Client struct {
	enabled     bool
	botToken    string
	recipientID []string
	zaloClient  *zalobot.BotAPI
	// zaloClient will be the actual go-zalo-bot SDK client
	// For now, we'll create a placeholder interface
}

// NewClient creates a new Zalo client
func NewClient(cfg config.ZaloConfig) *Client {
	client := &Client{
		enabled:     cfg.Enabled,
		botToken:    cfg.BotToken,
		recipientID: cfg.RecipientID,
	}

	if client.enabled {
		// Initialize the Zalo bot SDK here
		// Example: client.zaloClient = zalobot.NewClient(cfg.AppID, cfg.AppSecret)
		zaloClient, err := zalobot.New(cfg.BotToken, types.WithDebug(), types.WithRetries(2))

		if err != nil {
			log.Fatalf("Failed to initialize Zalo client: %v", err)
		}
		client.zaloClient = zaloClient

		webhookInfo, err := zaloClient.GetWebhookInfo()
		if err != nil {
			log.Fatalf("Failed to get Zalo webhook info: %v", err)
		}
		if webhookInfo.URL != cfg.WebhookURL {
			err = zaloClient.DeleteWebhook()
			if err != nil {
				log.Fatalf("Failed to delete existing Zalo webhook: %v", err)
			}
			err = zaloClient.SetWebhook(types.WebhookConfig{
				URL:         cfg.WebhookURL,
				SecretToken: cfg.VerifyToken,
			})
			if err != nil {
				log.Fatalf("Failed to set Zalo webhook: %v", err)
			}
			log.Printf("Warning: Zalo webhook URL mismatch. Expected: %s, Got: %s", cfg.WebhookURL, webhookInfo.URL)
		}
		log.Println("Zalo client initialized")
	}

	return client
}

// SendWebhookNotification sends a notification about a webhook event to Zalo
func (c *Client) SendWebhookNotification(event *models.WebhookEvent) error {
	if !c.enabled {
		log.Println("Zalo notifications are disabled")
		return nil
	}

	message := c.formatWebhookMessage(event)
	for _, recipientID := range c.recipientID {
		err := c.SendTextMessage(recipientID, message)
		if err != nil {
			log.Printf("Failed to send Zalo message to %s: %v", recipientID, err)
		}
	}
	return nil
}

// SendTextMessage sends a text message to a recipient
func (c *Client) SendTextMessage(recipientID, message string) error {
	if !c.enabled {
		return nil
	}

	// TODO: Implement actual Zalo bot SDK call
	// Example using go-zalo-bot SDK:
	// err := c.zaloClient.SendTextMessage(recipientID, message)
	// if err != nil {
	//     return fmt.Errorf("failed to send Zalo message: %w", err)
	// }

	// For now, just log the message
	log.Printf("Sending Zalo message to %s: %s", recipientID, message)

	// Simulate the SDK call
	// In production, replace this with actual SDK implementation
	return c.mockSendMessage(recipientID, message)
}

// mockSendMessage simulates sending a message (placeholder)
// Replace this with actual go-zalo-bot SDK implementation
func (c *Client) mockSendMessage(recipientID, message string) error {
	// TODO: Replace with actual implementation:
	/*
		import "github.com/your-org/go-zalo-bot"

		// Initialize client (in NewClient)
		zaloClient := zalobot.NewClient(c.appID, c.appSecret)

		// Send message
		req := &zalobot.SendTextMessageRequest{
			RecipientID: recipientID,
			Message: message,
		}
		resp, err := zaloClient.SendTextMessage(req)
		if err != nil {
			return fmt.Errorf("failed to send message: %w", err)
		}
		log.Printf("Message sent successfully: %v", resp)
	*/

	log.Printf("[MOCK] Would send to Zalo - Recipient: %s, Message: %s", recipientID, message)
	return nil
}

// formatWebhookMessage formats a webhook event into a user-friendly message
func (c *Client) formatWebhookMessage(event *models.WebhookEvent) string {
	message := fmt.Sprintf(
		"🔔 Webhook Event Received\n\n"+
			"Type: %s\n"+
			"ID: %s\n"+
			"Timestamp: %s\n",
		event.Type,
		event.ID,
		event.Timestamp.Format("2006-01-02 15:04:05"),
	)

	if len(event.Data) > 0 {
		message += "\nData:\n"
		for key, value := range event.Data {
			message += fmt.Sprintf("  • %s: %v\n", key, value)
		}
	}

	return message
}

// SendCustomMessage sends a custom formatted message
func (c *Client) SendCustomMessage(recipientID, message string) error {
	return c.SendTextMessage(recipientID, message)
}

// GetRecipientIDs returns the list of recipient IDs
func (c *Client) GetRecipientIDs() []string {
	return c.recipientID
}
