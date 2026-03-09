
terraform {
  required_version = "> 1.0"

  required_providers {
    docker = {
      source = "kreuzwerker/docker"
    }
  }
}

resource "docker_image" "postgres" {
  name = "postgres:15"
}

resource "docker_volume" "postgres_data" {
  name = "${var.name}-postgres-data"
}

resource "docker_container" "postgres" {
  name         = "${var.name}_postgres"
  image        = docker_image.postgres.latest
  network_mode = var.network
  env = [
    "POSTGRES_USER=${var.postgres_user}",
    "POSTGRES_PASSWORD=${var.postgres_password}",
    "POSTGRES_DB=${var.postgres_db}"
  ]
  volumes {
    volume_name    = docker_volume.postgres_data.name
    container_path = "/var/lib/postgresql/data"
  }
}
