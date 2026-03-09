
output "id" {
  value = docker_container.postgres.id
}

output "name" {
  value = docker_container.postgres.name
}

output "host" {
  description = "PostgreSQL host (container name for Docker networking)."
  value       = docker_container.postgres.name
}

output "port" {
  description = "PostgreSQL port."
  value       = "5432"
}

output "database_url" {
  description = "PostgreSQL connection URL."
  value       = "postgresql://${var.postgres_user}:${var.postgres_password}@${docker_container.postgres.name}:5432/${var.postgres_db}"
}
