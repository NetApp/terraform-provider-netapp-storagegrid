# a client certificate, by its display name (if multiple certificates share the name, use certificate_id)
data "netapp-storagegrid_grid_client_certificate" "by_display_name" {
  # required to know which system to interface with
  cx_profile_name = "grid1"
  display_name    = "test"
}

# or by its certificate_id
data "netapp-storagegrid_grid_client_certificate" "by_id" {
  cx_profile_name = "grid1"
  certificate_id  = "12345678-1234-1234-1234-1234567890ab"
}

output "client_certificate_allow_prometheus" {
  value = data.netapp-storagegrid_grid_client_certificate.by_display_name.allow_prometheus
}

output "client_certificate_public_key" {
  value = data.netapp-storagegrid_grid_client_certificate.by_display_name.public_key
}
