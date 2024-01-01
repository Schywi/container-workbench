
output "archive_file_output_path" {
  value = data.archive_file.default.output_path
}

output "archive_file_output_md5" {
  value = data.archive_file.default.output_md5
}

output "storage_bucket_object_name" {
  value = google_storage_bucket_object.default.name
}
