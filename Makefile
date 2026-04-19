build:
	@docker build --network=host -t url-shortener-api-latest .

run:
	@docker run -p 3000:3000 url-shortener-api-latest

create-docs:
	@swag init -g ./cmd/main.go
