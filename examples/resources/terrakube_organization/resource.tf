resource "terrakube_organization" "platform" {
  name           = "platform"
  description    = "Infrastructure owned by the platform team"
  execution_mode = "remote"
  icon           = "FaBicycle:#1818ff"
}
