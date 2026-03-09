variable "name" {
  description = "Project name used as resource prefix."
  type        = string
}

variable "postgres_user" {
  description = "PostgreSQL master username."
  type        = string
  default     = "app"
}

variable "postgres_password" {
  description = "PostgreSQL master password."
  type        = string
  sensitive   = true
  default     = "app"
}

variable "postgres_db" {
  description = "PostgreSQL database name."
  type        = string
  default     = "app"
}

variable "instance_class" {
  description = "RDS instance class."
  type        = string
  default     = "db.t3.micro"
}

variable "allocated_storage" {
  description = "Allocated storage in GB."
  type        = number
  default     = 20
}

variable "engine_version" {
  description = "PostgreSQL engine version."
  type        = string
  default     = "15"
}

variable "subnet_ids" {
  description = "List of subnet IDs for the DB subnet group."
  type        = list(string)
  default     = []
}

variable "vpc_security_group_ids" {
  description = "List of VPC security group IDs."
  type        = list(string)
  default     = []
}
