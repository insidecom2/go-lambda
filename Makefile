.PHONY: build deploy invoke update

FUNCTION_NAME=echo-api
ENDPOINT=http://localhost:4566

build:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 \
	go build -tags lambda.norpc -o bootstrap ./cmd/api
	zip -j -FS function.zip bootstrap

deploy: build
	aws --endpoint-url=$(ENDPOINT) lambda create-function \
		--function-name $(FUNCTION_NAME) \
		--runtime provided.al2023 \
		--handler bootstrap \
		--architectures arm64 \
		--role arn:aws:iam::000000000000:role/lambda-role \
		--zip-file fileb://function.zip

update: build
	aws --endpoint-url=$(ENDPOINT) lambda update-function-code \
		--function-name $(FUNCTION_NAME) \
		--zip-file fileb://function.zip

invoke:
	aws --endpoint-url=$(ENDPOINT) lambda invoke \
		--function-name $(FUNCTION_NAME) \
		--payload fileb://event.json \
		--cli-binary-format raw-in-base64-out \
		response.json
