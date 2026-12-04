package scaleway

import (
	"context"
	"slices"

	mongodb "github.com/scaleway/scaleway-sdk-go/api/mongodb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/turbot/steampipe-plugin-sdk/v6/grpc/proto"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin"
	"github.com/turbot/steampipe-plugin-sdk/v6/plugin/transform"
)

//// TABLE DEFINITION

func tableScalewayMongoDBInstance(_ context.Context) *plugin.Table {
	return &plugin.Table{
		Name:              "scaleway_mongodb_instance",
		Description:       "A Managed MongoDB® Database Instance is a fully managed MongoDB® deployment of one or more nodes.",
		GetMatrixItemFunc: BuildRegionList,
		List: &plugin.ListConfig{
			Hydrate: listMongoDBInstances,
			KeyColumns: []*plugin.KeyColumn{
				{
					Name:    "name",
					Require: plugin.Optional,
				},
				{
					Name:    "region",
					Require: plugin.Optional,
				},
				{
					Name:    "project",
					Require: plugin.Optional,
				},
				{
					Name:    "organization",
					Require: plugin.Optional,
				},
			},
		},
		Get: &plugin.GetConfig{
			Hydrate:    getMongoDBInstance,
			KeyColumns: plugin.AllColumns([]string{"id", "region"}),
		},
		Columns: []*plugin.Column{
			{
				Name:        "name",
				Description: "The user-defined name of the instance.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "id",
				Description: "An unique identifier of the instance.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ID"),
			},
			{
				Name:        "status",
				Description: "The current status of the instance.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Status").Transform(transform.ToString),
			},
			{
				Name:        "version",
				Description: "The MongoDB® major engine version of the instance.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "node_type",
				Description: "The node type of the instance.",
				Type:        proto.ColumnType_STRING,
			},
			{
				Name:        "node_amount",
				Description: "The number of nodes in the instance.",
				Type:        proto.ColumnType_INT,
			},
			{
				Name:        "volume",
				Description: "The volume where the instance stores its data, with its type and size in bytes.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "endpoints",
				Description: "The endpoints of the instance, each on a Private Network or on the public network, with its DNS record and port.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "snapshot_schedule",
				Description: "The automated snapshot schedule of the instance: whether it is enabled, its frequency in hours and retention in days.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "settings",
				Description: "The advanced settings applied to the instance.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "upgradable_versions",
				Description: "The MongoDB® versions the instance can be upgraded to.",
				Type:        proto.ColumnType_JSON,
			},
			{
				Name:        "created_at",
				Description: "The time when the instance was created.",
				Type:        proto.ColumnType_TIMESTAMP,
			},
			{
				Name:        "tags",
				Description: "A list of tags associated with the instance.",
				Type:        proto.ColumnType_JSON,
			},

			// Scaleway standard columns
			{
				Name:        "region",
				Description: "Specifies the region where the instance resides.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Region").Transform(transform.ToString),
			},
			{
				Name:        "project",
				Description: "The ID of the project where the instance resides.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("ProjectID"),
			},
			{
				Name:        "organization",
				Description: "The ID of the organization where the instance resides.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("OrganizationID"),
			},

			// Steampipe standard columns
			{
				Name:        "title",
				Description: "Title of the resource.",
				Type:        proto.ColumnType_STRING,
				Transform:   transform.FromField("Name"),
			},
		},
	}
}

//// LIST FUNCTION

func listMongoDBInstances(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	region := d.EqualsQualString("region")

	parseRegionData, err := scw.ParseRegion(region)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_mongodb_instance.listMongoDBInstances", "region_parsing_error", err)
		return nil, err
	}

	quals := d.EqualsQuals
	if quals["region"] != nil && quals["region"].GetStringValue() != region {
		return nil, nil
	}

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_mongodb_instance.listMongoDBInstances", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway Managed MongoDB® product
	mongodbApi := mongodb.NewAPI(client)

	// Managed MongoDB® is not available in every region
	if !slices.Contains(mongodbApi.Regions(), parseRegionData) {
		return nil, nil
	}

	req := &mongodb.ListInstancesRequest{
		Region: parseRegionData,
		Page:   scw.Int32Ptr(1),
	}
	// Additional filters
	if quals["name"] != nil {
		req.Name = scw.StringPtr(quals["name"].GetStringValue())
	}
	if quals["project"] != nil {
		req.ProjectID = scw.StringPtr(quals["project"].GetStringValue())
	}
	if quals["organization"] != nil {
		req.OrganizationID = scw.StringPtr(quals["organization"].GetStringValue())
	}

	// Retrieve the list of instances
	maxResult := int64(100)

	// Reduce the basic request limit down if the user has only requested a small number of rows
	limit := d.QueryContext.Limit
	if d.QueryContext.Limit != nil {
		if *limit < maxResult {
			maxResult = *limit
		}
	}
	req.PageSize = scw.Uint32Ptr(uint32(maxResult))

	var count int

	for {
		resp, err := mongodbApi.ListInstances(req, scw.WithContext(ctx))
		if err != nil {
			plugin.Logger(ctx).Error("scaleway_mongodb_instance.listMongoDBInstances", "query_error", err)
			return nil, err
		}

		for _, instance := range resp.Instances {
			d.StreamListItem(ctx, instance)

			// Increase the resource count by 1
			count++

			// Context can be cancelled due to manual cancellation or the limit has been hit
			if d.RowsRemaining(ctx) == 0 {
				return nil, nil
			}
		}

		// Stop when the last page has been read, or when the API returns an empty
		// page, which would otherwise loop forever if resources went away mid-listing
		if len(resp.Instances) == 0 || uint64(count) >= resp.TotalCount {
			break
		}
		req.Page = scw.Int32Ptr(*req.Page + 1)
	}

	return nil, nil
}

//// HYDRATE FUNCTIONS

func getMongoDBInstance(ctx context.Context, d *plugin.QueryData, _ *plugin.HydrateData) (interface{}, error) {
	region := d.EqualsQualString("region")

	parseRegionData, err := scw.ParseRegion(region)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_mongodb_instance.getMongoDBInstance", "region_parsing_error", err)
		return nil, err
	}

	if d.EqualsQuals["region"].GetStringValue() != region {
		return nil, nil
	}

	id := d.EqualsQuals["id"].GetStringValue()

	// No inputs
	if id == "" || region == "" {
		return nil, nil
	}

	// Create client
	client, err := getSessionConfig(ctx, d)
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_mongodb_instance.getMongoDBInstance", "connection_error", err)
		return nil, err
	}

	// Create SDK objects for Scaleway Managed MongoDB® product
	mongodbApi := mongodb.NewAPI(client)

	if !slices.Contains(mongodbApi.Regions(), parseRegionData) {
		return nil, nil
	}

	data, err := mongodbApi.GetInstance(&mongodb.GetInstanceRequest{
		InstanceID: id,
		Region:     parseRegionData,
	}, scw.WithContext(ctx))
	if err != nil {
		plugin.Logger(ctx).Error("scaleway_mongodb_instance.getMongoDBInstance", "query_error", err)
		if is404Error(err) {
			return nil, nil
		}
		return nil, err
	}

	return data, nil
}
