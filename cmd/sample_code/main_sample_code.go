package main_sample_code

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	echoadapter "github.com/awslabs/aws-lambda-go-api-proxy/echo"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type Message struct {
	ID int
}

const (
	queueName  = "orders-queue"
	totalJobs  = 10
	workerSize = 3
)

var echoLambda *echoadapter.EchoLambdaV2

func loadSqs() {
	ctx := context.Background()

	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(getEnv("AWS_DEFAULT_REGION", "")),
	)

	if err != nil {
		log.Fatal("Error...", err)
	}

	client := sqs.NewFromConfig(cfg, func(o *sqs.Options) {
		o.BaseEndpoint = aws.String(
			os.Getenv("SQS_ENDPOINT"),
		)
	})

	// 2. Create SQS queue
	created, err := client.CreateQueue(ctx, &sqs.CreateQueueInput{
		QueueName: aws.String(queueName),
	})
	if err != nil {
		log.Fatal(err)
	}

	queueURL := *created.QueueUrl

	fmt.Println("SQS Queue:", queueName)
	go producer(ctx, client, queueURL)
	consummer(ctx, client, queueURL)
}

func producer(ctx context.Context, client *sqs.Client, queueURL string) {

	for i := 1; i <= totalJobs; i++ {
		_, err := client.SendMessage(ctx, &sqs.SendMessageInput{
			QueueUrl:    aws.String(queueURL),
			MessageBody: aws.String(fmt.Sprintf("Order-%d", i)),
		})

		if err != nil {
			log.Fatal(err)
		}

		fmt.Println("Sent:", i)
		time.Sleep(1 * time.Second)
	}

}

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	// routes.New(e, nil)

	// cfg := config.Config{
	// 	AwsLambdaRuntimeApi: getEnv("AWS_LAMBDA_RUNTIME_API", ""),
	// }

	// if cfg.AwsLambdaRuntimeApi == "" {
	// 	log.Println("Starting Echo server on :8080")
	// 	if err := e.Start(":8080"); err != nil {
	// 		log.Fatal(err)
	// 	}
	// 	return
	// }

	echoLambda = echoadapter.NewV2(e)
}

func handler(
	ctx context.Context,
	req events.APIGatewayV2HTTPRequest,
) (events.APIGatewayV2HTTPResponse, error) {
	return echoLambda.ProxyWithContext(ctx, req)
}

// func main() {
// lambda.Start(handler)
// }
func main() {
	loadSqs()
}

func consummer(ctx context.Context, client *sqs.Client, queueURL string) {
	jobs := make(chan types.Message)

	var wg sync.WaitGroup
	for i := 1; i <= workerSize; i++ {
		wg.Add(1)
		go func() {
			woker(i, jobs, &wg, client, ctx, queueURL)
		}()
	}

	// received := 0

loop:
	for {
		result, err := client.ReceiveMessage(
			ctx,
			&sqs.ReceiveMessageInput{
				QueueUrl:            aws.String(queueURL),
				MaxNumberOfMessages: 10,
				WaitTimeSeconds:     2,
				VisibilityTimeout:   30,
			},
		)

		if err != nil {
			log.Fatal(err)
		}

		// for _, msg := range result.Messages {
		// 	jobs <- msg
		// 	received++
		// }
		for _, msg := range result.Messages {
			select {
			case jobs <- msg:
				log.Println("Message dispatched:", *msg.Body)

			case <-ctx.Done():
				break loop
			}
		}
	}

	// 8. Stop workers after all messages are dispatched
	close(jobs)

	wg.Wait()

	fmt.Println("All workers completed")
}

func woker(id int, jobs <-chan types.Message, wg *sync.WaitGroup, client *sqs.Client, ctx context.Context, queueURL string) {
	defer wg.Done()
	for job := range jobs {
		fmt.Printf("Hello woker: %d , job %v \n", id, *job.Body)
		time.Sleep(2 * time.Second)

		_, err := client.DeleteMessage(
			ctx,
			&sqs.DeleteMessageInput{
				QueueUrl:      aws.String(queueURL),
				ReceiptHandle: job.ReceiptHandle,
			},
		)

		if err != nil {
			fmt.Printf("Cannot delete messsage %v", err)
		}

	}
}

func getEnv(name, defaultVal string) string {
	value, exists := os.LookupEnv(name)
	if !exists {
		return defaultVal
	}

	return value
}
