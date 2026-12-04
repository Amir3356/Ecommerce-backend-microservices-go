package services

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net"
	"net/smtp"
	"os"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/pagination"

	"notification-service/models"
	"notification-service/repository"
)

// Message is what another service asks us to tell a user.
type Message struct {
	UserID  int64
	Email   string
	Name    string
	Type    string
	Subject string
	Text    string
}

// NotificationService records notifications and delivers them by email.
type NotificationService struct {
	repo *repository.NotificationRepository
}

func NewNotificationService(repo *repository.NotificationRepository) *NotificationService {
	return &NotificationService{repo: repo}
}

// Notify saves the notification, then emails it. A failed email is
// recorded with status "failed" rather than returned as an error, so the
// notification still shows up in the user's list.
func (s *NotificationService) Notify(ctx context.Context, m Message) (models.Notification, error) {
	n := models.Notification{
		UserID:    m.UserID,
		Type:      m.Type,
		Channel:   "email",
		Recipient: m.Email,
		Subject:   m.Subject,
		Message:   m.Text,
		Status:    models.StatusPending,
	}
	if err := s.repo.Create(ctx, &n); err != nil {
		return n, err
	}

	status := models.StatusSent
	var err error
	if strings.EqualFold(os.Getenv("MAIL_MAILER"), "smtp") {
		err = sendSMTP(m)
	} else {
		err = mail.To(mail.Addr(m.Email, m.Name)).Send(ctx, mail.Message{
			Subject: m.Subject,
			Text:    m.Text,
		})
	}
	if err != nil {
		slog.ErrorContext(ctx, "could not send notification email", "notification_id", n.ID, "error", err)
		status = models.StatusFailed
	}

	return n, s.repo.Update(ctx, &n, db.Values{"status": status})
}

func sendSMTP(m Message) error {
	host := strings.TrimSpace(os.Getenv("MAIL_HOST"))
	port := strings.TrimSpace(os.Getenv("MAIL_PORT"))
	if port == "" {
		port = "587"
	}
	user := strings.TrimSpace(os.Getenv("MAIL_USERNAME"))
	pass := os.Getenv("MAIL_PASSWORD")
	enc := strings.ToLower(strings.TrimSpace(os.Getenv("MAIL_ENCRYPTION")))
	fromAddr := strings.TrimSpace(os.Getenv("MAIL_FROM_ADDRESS"))
	if fromAddr == "" {
		fromAddr = user
	}
	fromName := sanitizeHeader(os.Getenv("MAIL_FROM_NAME"))

	if host == "" || fromAddr == "" || m.Email == "" {
		return fmt.Errorf("smtp: missing MAIL_HOST, MAIL_FROM_ADDRESS, or recipient email")
	}

	fromHeader := fromAddr
	if fromName != "" {
		fromHeader = fmt.Sprintf("%s <%s>", fromName, fromAddr)
	}

	msg := strings.Join([]string{
		"From: " + fromHeader,
		"To: " + sanitizeHeader(m.Email),
		"Subject: " + sanitizeHeader(m.Subject),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=\"UTF-8\"",
		"",
		m.Text,
	}, "\r\n")

	addr := net.JoinHostPort(host, port)
	var auth smtp.Auth
	if user != "" {
		auth = smtp.PlainAuth("", user, pass, host)
	}

	if enc == "ssl" || enc == "smtps" || port == "465" {
		conn, err := tls.Dial("tcp", addr, &tls.Config{ServerName: host})
		if err != nil {
			return err
		}
		c, err := smtp.NewClient(conn, host)
		if err != nil {
			return err
		}
		defer c.Close()
		if auth != nil {
			if err := c.Auth(auth); err != nil {
				return err
			}
		}
		if err := c.Mail(fromAddr); err != nil {
			return err
		}
		if err := c.Rcpt(m.Email); err != nil {
			return err
		}
		w, err := c.Data()
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(msg)); err != nil {
			return err
		}
		if err := w.Close(); err != nil {
			return err
		}
		return c.Quit()
	}

	return smtp.SendMail(addr, auth, fromAddr, []string{m.Email}, []byte(msg))
}

func sanitizeHeader(v string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(strings.TrimSpace(v))
}

func (s *NotificationService) List(ctx context.Context, page pagination.Page, ownerID int64, unreadOnly bool) (*pagination.Paginator[models.Notification], error) {
	return s.repo.Paginate(ctx, page, ownerID, unreadOnly)
}

func (s *NotificationService) Find(ctx context.Context, id int64, ownerID int64) (models.Notification, error) {
	return s.repo.Find(ctx, id, ownerID)
}

// MarkRead marks the notification read; reading it twice keeps the first time.
func (s *NotificationService) MarkRead(ctx context.Context, n *models.Notification) error {
	if n.ReadAt != nil {
		return nil
	}

	return s.repo.Update(ctx, n, db.Values{"read_at": time.Now().UTC()})
}
