output "host" {
  description = "ElastiCache Redis primary endpoint."
  value       = aws_elasticache_cluster.redis.cache_nodes[0].address
}

output "port" {
  description = "ElastiCache Redis port."
  value       = aws_elasticache_cluster.redis.cache_nodes[0].port
}

output "url" {
  description = "Redis connection URL."
  value       = "redis://${aws_elasticache_cluster.redis.cache_nodes[0].address}:${aws_elasticache_cluster.redis.cache_nodes[0].port}"
}
