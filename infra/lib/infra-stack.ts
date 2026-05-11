import * as cdk from 'aws-cdk-lib';
import { Construct } from 'constructs';
import * as dynamodb from 'aws-cdk-lib/aws-dynamodb';
import * as s3 from 'aws-cdk-lib/aws-s3';
import * as lambda from 'aws-cdk-lib/aws-lambda';
import * as events from 'aws-cdk-lib/aws-events';
import * as targets from 'aws-cdk-lib/aws-events-targets';
import * as iam from 'aws-cdk-lib/aws-iam';
import * as apigwv2 from 'aws-cdk-lib/aws-apigatewayv2';
import * as apigwv2_integrations from 'aws-cdk-lib/aws-apigatewayv2-integrations';
import * as path from 'path';

export class InfraStack extends cdk.Stack {
  constructor(scope: Construct, id: string, props?: cdk.StackProps) {
    super(scope, id, props);

    // 1. Database (DynamoDB)
    const table = new dynamodb.Table(this, 'OrgTable', {
      tableName: 'SOPRuns-Org_v1',
      billingMode: dynamodb.BillingMode.PAY_PER_REQUEST,
      partitionKey: { name: 'PK', type: dynamodb.AttributeType.STRING },
      sortKey: { name: 'SK', type: dynamodb.AttributeType.STRING },
      removalPolicy: cdk.RemovalPolicy.DESTROY,
    });

    table.addGlobalSecondaryIndex({
      indexName: 'GSI1',
      partitionKey: { name: 'GSI1PK', type: dynamodb.AttributeType.STRING },
      sortKey: { name: 'GSI1SK', type: dynamodb.AttributeType.STRING },
      projectionType: dynamodb.ProjectionType.ALL,
    });

    table.addGlobalSecondaryIndex({
      indexName: 'GSI2',
      partitionKey: { name: 'GSI2PK', type: dynamodb.AttributeType.STRING },
      sortKey: { name: 'GSI2SK', type: dynamodb.AttributeType.STRING },
      projectionType: dynamodb.ProjectionType.ALL,
    });

    // 2. Object Storage (S3)
    const bucket = new s3.Bucket(this, 'PrimaryBucket', {
      bucketName: 'sopruns-primary-prod', // CDK will add a random suffix if not physically named, but we explicitly name it here. Note: could cause conflict if globally exists. We'll leave exact name as requested.
      removalPolicy: cdk.RemovalPolicy.DESTROY,
      autoDeleteObjects: true,
      blockPublicAccess: s3.BlockPublicAccess.BLOCK_ALL,
      enforceSSL: true,
    });

    // 3. Compute (Lambda)
    const backendLambda = new lambda.Function(this, 'BackendLambda', {
      functionName: 'SOPRunsBackendLambda-Prod',
      runtime: lambda.Runtime.PROVIDED_AL2023,
      handler: 'bootstrap',
      architecture: lambda.Architecture.ARM_64,
      code: lambda.Code.fromAsset(path.join(__dirname, '../../backend/dist')),
      timeout: cdk.Duration.seconds(30),
      memorySize: 512,
      environment: {
        TABLE_NAME: table.tableName,
        BUCKET_NAME: bucket.bucketName,
      },
      logRetention: cdk.aws_logs.RetentionDays.ONE_MONTH,
    });

    // 4. IAM Permissions
    table.grantReadWriteData(backendLambda);
    bucket.grantReadWrite(backendLambda);
    
    // SES SendEmail permission
    backendLambda.addToRolePolicy(new iam.PolicyStatement({
      actions: ['ses:SendEmail', 'ses:SendRawEmail'],
      resources: ['*'], // Ideally restricted to specific identities
    }));

    // 5. API Gateway (HTTP API)
    const httpApi = new apigwv2.HttpApi(this, 'HttpApi', {
      apiName: 'SOPRunsApi-Prod',
      createDefaultStage: true,
      corsPreflight: {
        allowOrigins: ['*'],
        allowMethods: [apigwv2.CorsHttpMethod.ANY],
        allowHeaders: ['Content-Type', 'Authorization', 'x-photo-base64'],
      },
    });

    // Add a default proxy integration to the Lambda
    const lambdaIntegration = new apigwv2_integrations.HttpLambdaIntegration('LambdaIntegration', backendLambda);
    
    httpApi.addRoutes({
      path: '/{proxy+}',
      methods: [apigwv2.HttpMethod.ANY],
      integration: lambdaIntegration,
    });

    // 6. Scheduling (EventBridge)
    const rule = new events.Rule(this, 'SchedulerRule', {
      ruleName: 'SOPRuns-Scheduler-Prod',
      schedule: events.Schedule.cron({ minute: '0', hour: '6' }), // 06:00 UTC (Modify for local time as needed)
    });

    rule.addTarget(new targets.LambdaFunction(backendLambda, {
      event: events.RuleTargetInput.fromObject({ source: 'eventbridge.scheduler', type: 'daily-fanout' }),
    }));

    // Outputs
    new cdk.CfnOutput(this, 'ApiEndpoint', {
      value: httpApi.url!,
      description: 'The HTTP API Endpoint',
    });
  }
}
