package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/skip2/go-qrcode"
)

type ShortenRequest struct {
	URL         string `json:"url" binding:"required"`
	CustomAlias string `json:"custom_alias"`
}

type ShortenResponse struct {
	OriginalURL string `json:"original_url"`
	ShortURL    string `json:"short_url"`
	ShortCode   string `json:"short_code"`
	QRCodePath  string `json:"qr_code_path"`
}

func ShortenHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req ShortenRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
			return
		}

		// Validate URL
		if !isValidURL(req.URL) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format. Must start with http:// or https://"})
			return
		}

		var shortCode string

		// Check if custom alias is provided
		if req.CustomAlias != "" {
			// Validate custom alias
			if len(req.CustomAlias) < 3 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Custom alias must be at least 3 characters"})
				return
			}

			if len(req.CustomAlias) > 20 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Custom alias must be maximum 20 characters"})
				return
			}

			// Check if alias already exists
			if CheckCodeExists(db, req.CustomAlias) {
				c.JSON(http.StatusBadRequest, gin.H{"error": "Custom alias already taken. Please choose another one."})
				return
			}

			shortCode = req.CustomAlias
		} else {
			// Generate unique short code
			shortCode = GenerateShortCode(6)
			for CheckCodeExists(db, shortCode) {
				shortCode = GenerateShortCode(6)
			}
		}

		// Save to database
		if err := SaveURL(db, req.URL, shortCode); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save URL"})
			return
		}

		// Generate QR Code
		qrPath, err := generateQRCode(shortCode, c.Request.Host)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate QR code"})
			return
		}

		// Build response 
		
		shortURL := fmt.Sprintf("http://%s/%s", c.Request.Host, shortCode)
		
		c.JSON(http.StatusOK, ShortenResponse{
			OriginalURL: req.URL,
			ShortURL:    shortURL,
			ShortCode:   shortCode,
			QRCodePath:  qrPath,
		})
	}
}

func RedirectHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		shortCode := c.Param("code")

		// Get URL from database
		mapping, err := GetURL(db, shortCode)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
			return
		}

		// Increment hit counter (non-blocking)
		go IncrementHits(db, shortCode)

		// Redirect
		c.Redirect(http.StatusMovedPermanently, mapping.OriginalURL)
	}
}

func StatsHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		shortCode := c.Param("code")

		mapping, err := GetURL(db, shortCode)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"short_code":   mapping.ShortCode,
			"original_url": mapping.OriginalURL,
			"hits":         mapping.Hits,
			"created_at":   mapping.CreatedAt,
		})
	}
}

func isValidURL(str string) bool {
	str = strings.TrimSpace(str)
	
	// Must start with http:// or https://
	if !strings.HasPrefix(str, "http://") && !strings.HasPrefix(str, "https://") {
		return false
	}

	u, err := url.Parse(str)
	if err != nil {
		return false
	}

	return u.Scheme != "" && u.Host != ""
}

func generateQRCode(shortCode, host string) (string, error) {
	// Create qr_codes directory if not exists
	qrDir := "./qr_codes"
	if err := os.MkdirAll(qrDir, 0755); err != nil {
		return "", err
	}

	// Generate QR code
	shortURL := fmt.Sprintf("http://%s/%s", host, shortCode)
	qrPath := filepath.Join(qrDir, shortCode+".png")

	err := qrcode.WriteFile(shortURL, qrcode.Medium, 256, qrPath)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("/qr/%s.png", shortCode), nil
}