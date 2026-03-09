output "host" {
  description = "RDS instance endpoint hostname."
  value       = aws_db_instance.postgres.address
}

output "port" {
  description = "RDS instance port."
  value       = aws_db_instance.postgres.port
}

output "database_url" {
  description = "PostgreSQL connection URL."
  value       = "postgresql://${var.postgres_user}:${var.postgres_password}@${aws_db_instance.postgres.address}:${aws_db_instance.postgres.port}/${var.postgres_db}"
  sensitive   = true
}

output "db_name" {
  description = "Database name."
  value       = aws_db_instance.postgres.db_name
}
