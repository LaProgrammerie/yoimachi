
terraform {
  required_version = "> 1.0"

  required_providers {
    docker = {
      source = "kreuzwerker/docker"
    }
  }
}

resource "docker_image" "redis" {
  name = "redis:6.2"
}

resource "docker_volume" "redis_data" {
  name = "${var.name}-redis-data"
}

resource "docker_container" "redis" {
  name         = "${var.name}_redis"
  image        = docker_image.redis.latest
  network_mode = var.network
  volumes {
    volume_name    = docker_volume.redis_data.name
    container_path = "/data"
  }
}
