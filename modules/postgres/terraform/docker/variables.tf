
variable "name" {
  description = "Name of the project."
}

variable "network" {
  description = "Current network."
}

variable "postgres_user" {
  description = "PostgreSQL user."
  default     = "app"
}

variable "postgres_password" {
  description = "PostgreSQL password."
  default     = "app"
}

variable "postgres_db" {
  description = "PostgreSQL database name."
  default     = "app"
}
