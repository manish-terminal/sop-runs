package db

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/asoasis/sopruns-backend/internal/models"
)

var client *dynamodb.Client
var tableName string

func Init() error {
	cfg, err := config.LoadDefaultConfig(context.TODO(), config.WithRegion("ap-south-1"))
	if err != nil {
		return fmt.Errorf("unable to load SDK config: %w", err)
	}
	client = dynamodb.NewFromConfig(cfg)
	tableName = os.Getenv("TABLE_NAME")
	if tableName == "" {
		tableName = "SOPRuns-Org_v1"
	}
	return nil
}

func GetClient() *dynamodb.Client { return client }
func GetTableName() string        { return tableName }

// --- Generic helpers ---

func putItem(ctx context.Context, item map[string]types.AttributeValue) error {
	_, err := client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item:      item,
	})
	return err
}

func getItem(ctx context.Context, pk, sk string) (map[string]types.AttributeValue, error) {
	out, err := client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	if err != nil {
		return nil, err
	}
	return out.Item, nil
}

func deleteItem(ctx context.Context, pk, sk string) error {
	_, err := client.DeleteItem(ctx, &dynamodb.DeleteItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"PK": &types.AttributeValueMemberS{Value: pk},
			"SK": &types.AttributeValueMemberS{Value: sk},
		},
	})
	return err
}

func queryByPKAndSKPrefix(ctx context.Context, pk, skPrefix string) ([]map[string]types.AttributeValue, error) {
	out, err := client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
			":sk": &types.AttributeValueMemberS{Value: skPrefix},
		},
	})
	if err != nil {
		return nil, err
	}
	return out.Items, nil
}

func queryGSI(ctx context.Context, indexName, pkName, pkVal, skName, skVal string) ([]map[string]types.AttributeValue, error) {
	out, err := client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		IndexName:              aws.String(indexName),
		KeyConditionExpression: aws.String(fmt.Sprintf("%s = :pk AND %s = :sk", pkName, skName)),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pkVal},
			":sk": &types.AttributeValueMemberS{Value: skVal},
		},
	})
	if err != nil {
		return nil, err
	}
	return out.Items, nil
}

func queryGSIWithPrefix(ctx context.Context, indexName, pkName, pkVal, skName, skPrefix string) ([]map[string]types.AttributeValue, error) {
	out, err := client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(tableName),
		IndexName:              aws.String(indexName),
		KeyConditionExpression: aws.String(fmt.Sprintf("%s = :pk AND begins_with(%s, :sk)", pkName, skName)),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pkVal},
			":sk": &types.AttributeValueMemberS{Value: skPrefix},
		},
	})
	if err != nil {
		return nil, err
	}
	return out.Items, nil
}

// --- Org ---

func CreateOrg(ctx context.Context, org models.Org) error {
	item, _ := attributevalue.MarshalMap(org)
	item["PK"] = &types.AttributeValueMemberS{Value: "ORG#" + org.ID}
	item["SK"] = &types.AttributeValueMemberS{Value: "META"}
	return putItem(ctx, item)
}

func GetOrg(ctx context.Context, orgID string) (*models.Org, error) {
	item, err := getItem(ctx, "ORG#"+orgID, "META")
	if err != nil || item == nil {
		return nil, err
	}
	var org models.Org
	if err := attributevalue.UnmarshalMap(item, &org); err != nil {
		return nil, err
	}
	return &org, nil
}

func UpdateOrg(ctx context.Context, org models.Org) error {
	return CreateOrg(ctx, org) // Overwrite
}

// --- User ---

func CreateUser(ctx context.Context, user models.User) error {
	item, _ := attributevalue.MarshalMap(user)
	item["PK"] = &types.AttributeValueMemberS{Value: "ORG#" + user.OrgID}
	item["SK"] = &types.AttributeValueMemberS{Value: "USER#" + user.ID}
	return putItem(ctx, item)
}

func GetUser(ctx context.Context, orgID, userID string) (*models.User, error) {
	item, err := getItem(ctx, "ORG#"+orgID, "USER#"+userID)
	if err != nil || item == nil {
		return nil, err
	}
	var user models.User
	if err := attributevalue.UnmarshalMap(item, &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	out, err := client.Scan(ctx, &dynamodb.ScanInput{
		TableName:        aws.String(tableName),
		FilterExpression: aws.String("begins_with(SK, :skp) AND email = :email"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":skp":   &types.AttributeValueMemberS{Value: "USER#"},
			":email": &types.AttributeValueMemberS{Value: email},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(out.Items) == 0 {
		return nil, nil
	}
	var user models.User
	if err := attributevalue.UnmarshalMap(out.Items[0], &user); err != nil {
		return nil, err
	}
	return &user, nil
}

func ListUsers(ctx context.Context, orgID string) ([]models.User, error) {
	items, err := queryByPKAndSKPrefix(ctx, "ORG#"+orgID, "USER#")
	if err != nil {
		return nil, err
	}
	users := make([]models.User, 0, len(items))
	for _, item := range items {
		var u models.User
		if err := attributevalue.UnmarshalMap(item, &u); err == nil {
			users = append(users, u)
		}
	}
	return users, nil
}

func DeleteUser(ctx context.Context, orgID, userID string) error {
	return deleteItem(ctx, "ORG#"+orgID, "USER#"+userID)
}

// --- Session ---

func CreateSession(ctx context.Context, sess models.Session) error {
	item, _ := attributevalue.MarshalMap(sess)
	item["PK"] = &types.AttributeValueMemberS{Value: "SESSION#" + sess.Token}
	item["SK"] = &types.AttributeValueMemberS{Value: "META"}
	ttl := sess.ExpiresAt.Unix()
	item["ttl"] = &types.AttributeValueMemberN{Value: fmt.Sprintf("%d", ttl)}
	return putItem(ctx, item)
}

func GetSession(ctx context.Context, token string) (*models.Session, error) {
	item, err := getItem(ctx, "SESSION#"+token, "META")
	if err != nil || item == nil {
		return nil, err
	}
	var sess models.Session
	if err := attributevalue.UnmarshalMap(item, &sess); err != nil {
		return nil, err
	}
	if sess.ExpiresAt.Before(time.Now()) {
		_ = DeleteSession(ctx, token)
		return nil, nil
	}
	return &sess, nil
}

func DeleteSession(ctx context.Context, token string) error {
	return deleteItem(ctx, "SESSION#"+token, "META")
}

// --- Checklist ---

func CreateChecklist(ctx context.Context, cl models.Checklist) error {
	item, _ := attributevalue.MarshalMap(cl)
	item["PK"] = &types.AttributeValueMemberS{Value: "ORG#" + cl.OrgID}
	item["SK"] = &types.AttributeValueMemberS{Value: "CL#" + cl.ID}
	return putItem(ctx, item)
}

func GetChecklist(ctx context.Context, orgID, clID string) (*models.Checklist, error) {
	item, err := getItem(ctx, "ORG#"+orgID, "CL#"+clID)
	if err != nil || item == nil {
		return nil, err
	}
	var cl models.Checklist
	if err := attributevalue.UnmarshalMap(item, &cl); err != nil {
		return nil, err
	}
	return &cl, nil
}

func ListChecklists(ctx context.Context, orgID string) ([]models.Checklist, error) {
	items, err := queryByPKAndSKPrefix(ctx, "ORG#"+orgID, "CL#")
	if err != nil {
		return nil, err
	}
	cls := make([]models.Checklist, 0, len(items))
	for _, item := range items {
		var c models.Checklist
		if err := attributevalue.UnmarshalMap(item, &c); err == nil {
			cls = append(cls, c)
		}
	}
	return cls, nil
}

func UpdateChecklist(ctx context.Context, cl models.Checklist) error {
	return CreateChecklist(ctx, cl)
}

func DeleteChecklist(ctx context.Context, orgID, clID string) error {
	return deleteItem(ctx, "ORG#"+orgID, "CL#"+clID)
}

// --- Schedule ---

func CreateSchedule(ctx context.Context, s models.Schedule) error {
	item, _ := attributevalue.MarshalMap(s)
	item["PK"] = &types.AttributeValueMemberS{Value: "ORG#" + s.OrgID}
	item["SK"] = &types.AttributeValueMemberS{Value: "SCHED#" + s.ID}
	return putItem(ctx, item)
}

func ListSchedules(ctx context.Context, orgID string) ([]models.Schedule, error) {
	items, err := queryByPKAndSKPrefix(ctx, "ORG#"+orgID, "SCHED#")
	if err != nil {
		return nil, err
	}
	scheds := make([]models.Schedule, 0, len(items))
	for _, item := range items {
		var s models.Schedule
		if err := attributevalue.UnmarshalMap(item, &s); err == nil {
			scheds = append(scheds, s)
		}
	}
	return scheds, nil
}

func GetSchedule(ctx context.Context, orgID, schedID string) (*models.Schedule, error) {
	item, err := getItem(ctx, "ORG#"+orgID, "SCHED#"+schedID)
	if err != nil || item == nil {
		return nil, err
	}
	var s models.Schedule
	if err := attributevalue.UnmarshalMap(item, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

func UpdateSchedule(ctx context.Context, s models.Schedule) error {
	return CreateSchedule(ctx, s)
}

func DeleteSchedule(ctx context.Context, orgID, schedID string) error {
	return deleteItem(ctx, "ORG#"+orgID, "SCHED#"+schedID)
}

// --- Run ---

func CreateRun(ctx context.Context, r models.Run) error {
	item, _ := attributevalue.MarshalMap(r)
	item["PK"] = &types.AttributeValueMemberS{Value: "ORG#" + r.OrgID}
	item["SK"] = &types.AttributeValueMemberS{Value: "CL#" + r.ChecklistID + "#RUN#" + r.ID}
	// GSI1: today's runs for org
	item["GSI1PK"] = &types.AttributeValueMemberS{Value: "ORG#" + r.OrgID}
	item["GSI1SK"] = &types.AttributeValueMemberS{Value: "DUE#" + r.DueDate}
	// GSI2: mobile feed for user
	item["GSI2PK"] = &types.AttributeValueMemberS{Value: "USER#" + r.AssignedTo}
	item["GSI2SK"] = &types.AttributeValueMemberS{Value: "ASSIGNED#" + r.DueDate}
	return putItem(ctx, item)
}

func GetRun(ctx context.Context, orgID, clID, runID string) (*models.Run, error) {
	item, err := getItem(ctx, "ORG#"+orgID, "CL#"+clID+"#RUN#"+runID)
	if err != nil || item == nil {
		return nil, err
	}
	var r models.Run
	if err := attributevalue.UnmarshalMap(item, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func UpdateRun(ctx context.Context, r models.Run) error {
	return CreateRun(ctx, r)
}

func ListRunsByOrg(ctx context.Context, orgID, date string) ([]models.Run, error) {
	items, err := queryGSI(ctx, "GSI1", "GSI1PK", "ORG#"+orgID, "GSI1SK", "DUE#"+date)
	if err != nil {
		return nil, err
	}
	runs := make([]models.Run, 0, len(items))
	for _, item := range items {
		var r models.Run
		if err := attributevalue.UnmarshalMap(item, &r); err == nil {
			runs = append(runs, r)
		}
	}
	return runs, nil
}

func ListRunsByUser(ctx context.Context, userID, date string) ([]models.Run, error) {
	items, err := queryGSI(ctx, "GSI2", "GSI2PK", "USER#"+userID, "GSI2SK", "ASSIGNED#"+date)
	if err != nil {
		return nil, err
	}
	runs := make([]models.Run, 0, len(items))
	for _, item := range items {
		var r models.Run
		if err := attributevalue.UnmarshalMap(item, &r); err == nil {
			runs = append(runs, r)
		}
	}
	return runs, nil
}

func ListRunsByUserHistory(ctx context.Context, userID string) ([]models.Run, error) {
	// Query GSI2 with only the PK to get all runs for this user
	items, err := queryGSIWithPrefix(ctx, "GSI2", "GSI2PK", "USER#"+userID, "GSI2SK", "ASSIGNED#")
	if err != nil {
		return nil, err
	}
	runs := make([]models.Run, 0, len(items))
	for _, item := range items {
		var r models.Run
		if err := attributevalue.UnmarshalMap(item, &r); err == nil {
			runs = append(runs, r)
		}
	}
	return runs, nil
}

// --- Step Evidence ---

func CreateStepEvidence(ctx context.Context, ev models.StepEvidence) error {
	item, _ := attributevalue.MarshalMap(ev)
	item["PK"] = &types.AttributeValueMemberS{Value: "ORG#" + ev.OrgID}
	item["SK"] = &types.AttributeValueMemberS{Value: fmt.Sprintf("RUN#%s#STEP#%d", ev.RunID, ev.StepNum)}
	return putItem(ctx, item)
}

func ListStepEvidence(ctx context.Context, orgID, runID string) ([]models.StepEvidence, error) {
	items, err := queryByPKAndSKPrefix(ctx, "ORG#"+orgID, "RUN#"+runID+"#STEP#")
	if err != nil {
		return nil, err
	}
	evs := make([]models.StepEvidence, 0, len(items))
	for _, item := range items {
		var e models.StepEvidence
		if err := attributevalue.UnmarshalMap(item, &e); err == nil {
			evs = append(evs, e)
		}
	}
	return evs, nil
}
