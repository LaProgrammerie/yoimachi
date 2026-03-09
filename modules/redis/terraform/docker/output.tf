
output "id" {
  value = docker_container.redis.id
}

output "name" {
  value = docker_container.redis.name
}

output "host" {
  description = "Redis host (container name for Docker networking)."
  value       = docker_container.redis.name
}

output "port" {
  description = "Redis port."
  value       = "6379"
}

output "url" {
  description = "Redis connection URL."
  value       = "redis://${docker_container.redis.name}:6379"
}
