# Read-only topology exercise. No plan or apply is required.
resource "aws_s3_bucket" "uploads" {
  bucket_prefix = "diagram-example-"
}

resource "aws_s3_bucket_versioning" "history" {
  bucket = aws_s3_bucket.uploads.id
  versioning_configuration {
    status = "Enabled"
  }
}
