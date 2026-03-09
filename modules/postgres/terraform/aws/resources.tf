# DB Subnet Group
resource "aws_db_subnet_group" "postgres" {
  count = length(var.subnet_ids) > 0 ? 1 : 0

  name       = "${var.name}-postgres"
  subnet_ids = var.subnet_ids

  tags = {
    Name = "${var.name}-postgres"
  }
}

# RDS PostgreSQL Instance
resource "aws_db_instance" "postgres" {
  identifier = "${var.name}-postgres"

  engine         = "postgres"
  engine_version = var.engine_version
  instance_class = var.instance_class

  allocated_storage = var.allocated_storage
  storage_encrypted = true

  db_name  = var.postgres_db
  username = var.postgres_user
  password = var.postgres_password

  db_subnet_group_name   = length(var.subnet_ids) > 0 ? aws_db_subnet_group.postgres[0].name : null
  vpc_security_group_ids = var.vpc_security_group_ids

  skip_final_snapshot = true

  tags = {
    Name = "${var.name}-postgres"
  }
}
