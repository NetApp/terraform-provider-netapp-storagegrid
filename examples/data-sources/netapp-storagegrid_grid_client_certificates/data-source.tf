# all the client certificates of the grid
data "netapp-storagegrid_grid_client_certificates" "all" {
  # required to know which system to interface with
  cx_profile_name = "grid1"
}

# only the client certificates that have a specific display_name
data "netapp-storagegrid_grid_client_certificates" "filtered" {
  cx_profile_name = "grid1"
  filter = {
    display_name = "test"
  }
}

output "client_certificate_display_names" {
  value = [for cert in data.netapp-storagegrid_grid_client_certificates.all.grid_client_certificates : cert.display_name]
}
