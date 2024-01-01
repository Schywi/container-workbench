data "archive_file" "default" {
  type        = "zip"
  output_path = "/tmp/${var.name}/function-source.zip"
  source_dir  = var.source_dir
}

resource "google_storage_bucket_object" "default" {
  name   = format("%s/%s-%s.zip", var.name, "function-source", data.archive_file.default.output_md5)
  bucket = var.bucket_name
  source = data.archive_file.default.output_path
}


