package mailclients

import (
	"context"
	"errors"
	"net/url"

	"mortenvistisen/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/aws/smithy-go"
	"github.com/mbvlabs/andurel/pkg/postmand"
)

type SES struct {
	client *sesv2.Client
	set    string
}

func NewSES(ctx context.Context, cfg config.Mail) (*SES, error) {
	opts := []func(*awsconfig.LoadOptions) error{awsconfig.WithRegion(cfg.SESRegion)}
	if cfg.SESAccessKeyID != "" || cfg.SESSecretAccessKey != "" {
		if cfg.SESAccessKeyID == "" || cfg.SESSecretAccessKey == "" {
			return nil, errors.New("both AWS_SES_ACCESS_KEY_ID and AWS_SES_SECRET_ACCESS_KEY are required for static credentials")
		}
		opts = append(opts, awsconfig.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(cfg.SESAccessKeyID, cfg.SESSecretAccessKey, "")))
	}
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return &SES{client: sesv2.NewFromConfig(awsCfg), set: cfg.SESConfigurationSet}, nil
}

func (s *SES) SendTransactional(ctx context.Context, data postmand.TransactionalPayload) error {
	to := &types.Destination{CcAddresses: data.Cc, BccAddresses: data.Bcc}
	if data.To != "" {
		to.ToAddresses = []string{data.To}
	}
	msg := sesMessage(data.Subject, data.HTMLBody, data.TextBody)
	for _, file := range data.Attachments {
		attachment := types.Attachment{
			FileName: aws.String(file.Name), RawContent: file.Content,
			ContentTransferEncoding: types.AttachmentContentTransferEncodingBase64,
		}
		if file.ContentType != "" {
			attachment.ContentType = aws.String(file.ContentType)
		}
		if file.Inline {
			attachment.ContentDisposition = types.AttachmentContentDispositionInline
		}
		msg.Attachments = append(msg.Attachments, attachment)
	}
	return s.send(ctx, to, data.From, data.ReplyTo, msg, data.Metadata, nil)
}

func (s *SES) SendMarketing(ctx context.Context, data postmand.MarketingPayload) error {
	if len(data.To) == 0 {
		return postmand.ValidationError{Err: postmand.ErrMissingRecipient}
	}
	link, err := url.Parse(data.UnsubscribeURL)
	if err != nil || link == nil || (link.Scheme != "https" && link.Scheme != "http") || link.Host == "" {
		return postmand.ValidationError{Err: errors.New("invalid unsubscribe URL")}
	}
	msg := sesMessage(data.Subject, data.HTMLBody, data.TextBody)
	msg.Headers = []types.MessageHeader{{Name: aws.String("List-Unsubscribe"), Value: aws.String("<" + link.String() + ">")}}
	for _, recipient := range data.To {
		if err := s.send(ctx, &types.Destination{ToAddresses: []string{recipient}}, data.From, data.ReplyTo, msg, data.Metadata, data.Tags); err != nil {
			return err
		}
	}
	return nil
}

func sesMessage(subject, html, text string) *types.Message {
	content := func(value string) *types.Content {
		return &types.Content{Data: aws.String(value), Charset: aws.String("UTF-8")}
	}
	msg := &types.Message{Subject: content(subject), Body: &types.Body{}}
	if html != "" {
		msg.Body.Html = content(html)
	}
	if text != "" {
		msg.Body.Text = content(text)
	}
	return msg
}

func (s *SES) send(ctx context.Context, to *types.Destination, from, replyTo string, msg *types.Message, metadata map[string]string, tags []string) error {
	input := &sesv2.SendEmailInput{Destination: to, FromEmailAddress: aws.String(from), Content: &types.EmailContent{Simple: msg}}
	if replyTo != "" {
		input.ReplyToAddresses = []string{replyTo}
	}
	if s.set != "" {
		input.ConfigurationSetName = aws.String(s.set)
	}
	for key, value := range metadata {
		input.EmailTags = append(input.EmailTags, types.MessageTag{Name: aws.String(key), Value: aws.String(value)})
	}
	for _, tag := range tags {
		input.EmailTags = append(input.EmailTags, types.MessageTag{Name: aws.String("tag"), Value: aws.String(tag)})
	}
	_, err := s.client.SendEmail(ctx, input)
	if apiErr, ok := errors.AsType[smithy.APIError](err); ok {
		switch apiErr.ErrorCode() {
		case "BadRequestException", "MessageRejected", "AccountSuspendedException", "SendingPausedException", "MailFromDomainNotVerifiedException", "NotFoundException":
			return postmand.PermanentError{Err: err}
		}
	}
	return err
}
