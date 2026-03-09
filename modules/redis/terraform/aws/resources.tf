# ElastiCache Subnet Group
resource "aws_elasticache_subnet_group" "redis" {
  count = length(var.subnet_ids) > 0 ? 1 : 0

  name       = "${var.name}-redis"
  subnet_ids = var.subnet_ids
}

# ElastiCache Redis Cluster
resource "aws_elasticache_cluster" "redis" {
  cluster_id = "${var.name}-redis"

  engine               = "redis"
  engine_version       = var.engine_version
  node_type            = var.node_type
  num_cache_nodes      = var.num_cache_nodes
  parameter_group_name = "default.redis7"
  port                 = 6379

  subnet_group_name  = length(var.subnet_ids) > 0 ? aws_elasticache_subnet_group.redis[0].name : null
  security_group_ids = var.security_group_ids

  tags = {
    Name = "${var.name}-redis"
  }
}
