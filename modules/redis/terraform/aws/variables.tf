variable "name" {
  description = "Project name used as resource prefix."
  type        = string
}

variable "node_type" {
  description = "ElastiCache node type."
  type        = string
  default     = "cache.t3.micro"
}

variable "engine_version" {
  description = "Redis engine version."
  type        = string
  default     = "7.0"
}

variable "num_cache_nodes" {
  description = "Number of cache nodes in the cluster."
  type        = number
  default     = 1
}

variable "subnet_ids" {
  description = "List of subnet IDs for the ElastiCache subnet group."
  type        = list(string)
  default     = []
}

variable "security_group_ids" {
  description = "List of security group IDs."
  type        = list(string)
  default     = []
}
