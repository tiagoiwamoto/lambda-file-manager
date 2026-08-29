#!/bin/bash
set -e

BUCKET_NAME="${BUCKET_NAME:-test-bucket}"
FUNCTION_NAME="${FUNCTION_NAME:-file-manager}"
REGION="${DEFAULT_REGION:-us-east-1}"

# LocalStack CLI fallback
AWSCLI="awslocal"

# Wait for S3 and Lambda to be available
sleep 5

# Create S3 bucket
$AWSCLI s3 mb "s3://${BUCKET_NAME}" --region "${REGION}"

# Prepare Lambda zip if the binary is mounted
if [ -f /lambda/bootstrap ]; then
    zip -j /tmp/function.zip /lambda/bootstrap
else
    echo "Lambda bootstrap not found at /lambda/bootstrap" >&2
    exit 1
fi

# Create IAM role (LocalStack accepts any ARN)
ROLE_ARN="arn:aws:iam::000000000000:role/lambda-role"

# Create Lambda function
$AWSCLI lambda create-function \
    --function-name "${FUNCTION_NAME}" \
    --runtime provided.al2 \
    --handler bootstrap \
    --zip-file fileb:///tmp/function.zip \
    --role "${ROLE_ARN}" \
    --environment "Variables={BUCKET_NAME=${BUCKET_NAME}}" \
    --memory-size 3008 \
    --timeout 900 \
    --region "${REGION}"

# Wait for the function to become active before attaching S3 notifications
$AWSCLI lambda wait function-active-v2 \
    --function-name "${FUNCTION_NAME}" \
    --region "${REGION}"

# Configure S3 trigger for object creation
CONFIG_FILE="/tmp/notification.json"
cat > "${CONFIG_FILE}" <<EOF
{
    "LambdaFunctionConfigurations": [
        {
            "LambdaFunctionArn": "arn:aws:lambda:${REGION}:000000000000:function:${FUNCTION_NAME}",
            "Events": ["s3:ObjectCreated:*"]
        }
    ]
}
EOF

$AWSCLI s3api put-bucket-notification-configuration \
    --bucket "${BUCKET_NAME}" \
    --notification-configuration "file://${CONFIG_FILE}"

echo "LocalStack init complete. Bucket: ${BUCKET_NAME}, Function: ${FUNCTION_NAME}"
