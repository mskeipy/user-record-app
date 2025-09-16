package aws

import (
	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"user-record-app/pkg/config"
)

func NewAwsSession() *session.Session {
	conf := &aws.Config{
		Region: aws.String(config.Global.AwsRegion),
		Credentials: credentials.NewStaticCredentials(
			config.Global.AwsAccessKeyID,
			config.Global.AwsSecretAccessKey,
			"",
		),
	}

	return session.Must(session.NewSession(conf))
}

func NewDynamoSession() *session.Session {
	sess := NewAwsSession()
	if config.Global.DynamoEndpoint != "" {
		sess.Config.Endpoint = aws.String(config.Global.DynamoEndpoint)
	}

	return session.Must(session.NewSession(sess.Config))
}
