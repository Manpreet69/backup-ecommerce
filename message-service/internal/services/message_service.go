package services

import (
	"fmt"

	"errors"
	"message-service/internal/models"
	"message-service/internal/templates"
)

type Sender interface {
	Send(message models.Message) error
}

type MessageService struct {
	emailSender Sender
	smsSender   Sender
}

func NewMessageService(
	emailSender Sender,
	smsSender Sender,
) *MessageService {
	return &MessageService{
		emailSender: emailSender,
		smsSender:   smsSender,
	}
}

func (s *MessageService) SendEmail(req models.EmailRequest) error {

	var content string

	switch req.Template {

	case "otp":

		content = templates.OTPTemplate(
			req.Data["name"].(string),
			req.Data["otp"].(string),
		)

	case "welcome":

		content = templates.WelcomeTemplate(
			req.Data["name"].(string),
		)

	case "verify_email":

		content = templates.VerifyEmailTemplate(
			req.Data["name"].(string),
			req.Data["link"].(string),
		)

	case "reset_password":

		content = templates.ResetPasswordTemplate(
			req.Data["name"].(string),
			req.Data["link"].(string),
		)

	case "update_password":

		content = templates.UpdatePasswordTemplate(
			req.Data["name"].(string),
			req.Data["link"].(string),
		)

	case "order_created":

		content = templates.OrderCreatedTemplate(
			req.Data["name"].(string),
			req.Data["order_id"].(string),
			req.Data["total_amount"].(string),
			req.Data["status"].(string),
			req.Data["shipping_address"].(string),
			req.Data["seller_summary"].(string),
			req.Data["invoice_items_html"].(string),
		)

	case "order_delivered":

		content = templates.OrderDeliveredTemplate(
			req.Data["name"].(string),
			req.Data["order_id"].(string),
			req.Data["total_amount"].(string),
			req.Data["status"].(string),
			req.Data["shipping_address"].(string),
			req.Data["seller_summary"].(string),
			req.Data["invoice_items_html"].(string),
		)

	default:

		return errors.New("no template found")
	}
	message := models.Message{
		To:       req.To,
		Subject:  req.Subject,
		Content:  content,
		Template: req.Template,
	}

	return s.emailSender.Send(message)
}
func (s *MessageService) SendSMS(
	req models.SMSRequest,
) error {

	content := ""

	switch req.Template {

	case "otp":

		otp := fmt.Sprintf(
			"%v",
			req.Data["otp"],
		)

		content = templates.OTPSMSTemplate(
			otp,
		)

	default:
		content = "No template found"
	}

	message := models.Message{
		To:       req.To,
		Content:  content,
		Template: req.Template,
	}

	return s.smsSender.Send(message)
}
