variable "name" {
  description = "Project name used as function name and resource prefix."
  type        = string
}

variable "php_layer" {
  description = "ARN of the Bref PHP Lambda layer."
  type        = string
  default     = "arn:aws:lambda:eu-west-3:209497400698:layer:php-81-fpm:16"
}

variable "entrypoint" {
  description = "Bref PHP handler entrypoint."
  type        = string
  default     = "public/index.php"
}

variable "aws_region" {
  description = "AWS region for all resources."
  type        = string
  default     = "eu-west-3"
}

variable "env" {
  description = "Environment variables for the Lambda function."
  type        = map(any)
  default     = {}
}
