# S3 deployment bucket
resource "aws_s3_bucket" "lambda_bucket" {
  bucket        = "${var.name}-${terraform.workspace}"
  force_destroy = true
}

resource "aws_s3_bucket_acl" "lambda_bucket_acl" {
  bucket = aws_s3_bucket.lambda_bucket.id
  acl    = "private"
}

# Package application
data "archive_file" "lambda_application" {
  type        = "zip"
  source_dir  = "${path.module}/../../application"
  output_path = "${path.module}/.build/${var.name}.zip"
}

resource "aws_s3_object" "lambda_application" {
  bucket = aws_s3_bucket.lambda_bucket.id
  key    = "${var.name}.zip"
  source = data.archive_file.lambda_application.output_path
  etag   = filemd5(data.archive_file.lambda_application.output_path)
}

# Lambda function definition
resource "aws_lambda_function" "application" {
  function_name = var.name

  s3_bucket = aws_s3_bucket.lambda_bucket.id
  s3_key    = aws_s3_object.lambda_application.key

  runtime     = "provided.al2"
  layers      = [var.php_layer]
  handler     = var.entrypoint
  memory_size = 1024
  timeout     = 28

  source_code_hash = data.archive_file.lambda_application.output_base64sha256

  role = aws_iam_role.lambda_exec.arn

  environment {
    variables = var.env
  }
}

resource "aws_cloudwatch_log_group" "application" {
  name              = "/aws/lambda/${aws_lambda_function.application.function_name}"
  retention_in_days = 30
}

resource "aws_iam_role" "lambda_exec" {
  name = "${var.name}-lambda-exec"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [{
      Action = "sts:AssumeRole"
      Effect = "Allow"
      Sid    = ""
      Principal = {
        Service = "lambda.amazonaws.com"
      }
    }]
  })
}

resource "aws_iam_role_policy_attachment" "lambda_policy" {
  role       = aws_iam_role.lambda_exec.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}
