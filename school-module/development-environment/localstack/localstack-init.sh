#!/bin/bash

# Cria a fila com uma DLQ <NOME>_DLQ, que recebe a mensagem depois de 5 entregas, como em
# deploy/aws/terraform/messaging.tf. Sem ela, uma mensagem que sempre falha é reentregue
# para sempre.
create_queue() {
  awslocal sqs create-queue --queue-name "$1_DLQ"
  awslocal sqs create-queue --queue-name "$1" --attributes \
    "{\"RedrivePolicy\":\"{\\\"deadLetterTargetArn\\\":\\\"arn:aws:sqs:us-east-1:000000000000:$1_DLQ\\\",\\\"maxReceiveCount\\\":\\\"5\\\"}\"}"
}

awslocal sns create-topic --name SCHOOL_ENROLLMENT
create_queue SCHOOL_ENROLLMENT_FINANCIAL
awslocal sns subscribe --topic-arn arn:aws:sns:us-east-1:000000000000:SCHOOL_ENROLLMENT \
         --protocol sqs \
         --notification-endpoint arn:aws:sqs:us-east-1:000000000000:SCHOOL_ENROLLMENT_FINANCIAL

awslocal sns create-topic --name SCHOOL_COURSE
create_queue SCHOOL_COURSE_FINANCIAL
awslocal sns subscribe --topic-arn arn:aws:sns:us-east-1:000000000000:SCHOOL_COURSE \
         --protocol sqs \
         --notification-endpoint arn:aws:sqs:us-east-1:000000000000:SCHOOL_COURSE_FINANCIAL

awslocal sns create-topic --name SCHOOL_STUDENT
create_queue SCHOOL_STUDENT_FINANCIAL
awslocal sns subscribe --topic-arn arn:aws:sns:us-east-1:000000000000:SCHOOL_STUDENT \
         --protocol sqs \
         --notification-endpoint arn:aws:sqs:us-east-1:000000000000:SCHOOL_STUDENT_FINANCIAL

awslocal sns create-topic --name FINANCIAL_INSTALLMENT
create_queue FINANCIAL_INSTALLMENT_SCHOOL
awslocal sns subscribe --topic-arn arn:aws:sns:us-east-1:000000000000:FINANCIAL_INSTALLMENT \
         --protocol sqs \
         --notification-endpoint arn:aws:sqs:us-east-1:000000000000:FINANCIAL_INSTALLMENT_SCHOOL

awslocal s3api create-bucket --bucket meu-bucket --acl public-read

echo "localstack emulator started"