---
title: "Steampipe Table: scaleway_mongodb_instance - Query Scaleway Managed MongoDB® Database Instances using SQL"
description: "Allows users to query Scaleway Managed MongoDB® Database Instances, including their version, nodes, volume, endpoints and snapshot schedule."
---

# Table: scaleway_mongodb_instance - Query Scaleway Managed MongoDB® Database Instances using SQL

Scaleway Managed MongoDB® runs fully managed MongoDB® Database Instances. An instance is made of one or more nodes of a given node type, stores its data on a volume, and is reachable through endpoints on Private Networks or on the public network.

Instances are regional resources.

## Table Usage Guide

The `scaleway_mongodb_instance` table provides insights into the Managed MongoDB® Database Instances of your Scaleway Projects. As a database administrator or a security engineer, use it to review the versions and sizes of your instances, to check which of them take automated snapshots, or to see which networks can reach them.

**Important Notes**
- Managed MongoDB® is not available in every region, so the regions without it are skipped.

## Examples

### Basic info
Explore the instances of your Projects, their version and size.

```sql+postgres
select
  name,
  id,
  status,
  version,
  node_type,
  node_amount,
  region,
  project
from
  scaleway_mongodb_instance;
```

```sql+sqlite
select
  name,
  id,
  status,
  version,
  node_type,
  node_amount,
  region,
  project
from
  scaleway_mongodb_instance;
```

### List instances without automated snapshots
Identify instances that take no scheduled snapshot of their data.

```sql+postgres
select
  name,
  id,
  region,
  snapshot_schedule
from
  scaleway_mongodb_instance
where
  not coalesce((snapshot_schedule ->> 'enabled')::boolean, false);
```

```sql+sqlite
select
  name,
  id,
  region,
  snapshot_schedule
from
  scaleway_mongodb_instance
where
  coalesce(json_extract(snapshot_schedule, '$.enabled'), 0) = 0;
```

### List the endpoints of each instance
Determine where each instance can be reached from, on a Private Network or on the public network.

```sql+postgres
select
  i.name,
  e ->> 'dns_record' as dns_record,
  e ->> 'port' as port,
  e -> 'private_network' ->> 'private_network_id' as private_network_id,
  e -> 'public_network' is not null as is_public
from
  scaleway_mongodb_instance as i,
  jsonb_array_elements(i.endpoints) as e;
```

```sql+sqlite
select
  i.name,
  json_extract(e.value, '$.dns_record') as dns_record,
  json_extract(e.value, '$.port') as port,
  json_extract(e.value, '$.private_network.private_network_id') as private_network_id,
  json_extract(e.value, '$.public_network') is not null as is_public
from
  scaleway_mongodb_instance as i,
  json_each(i.endpoints) as e;
```

### List instances with an upgrade available
Find instances that can be upgraded to a newer MongoDB® version.

```sql+postgres
select
  name,
  id,
  version,
  upgradable_versions
from
  scaleway_mongodb_instance
where
  jsonb_array_length(upgradable_versions) > 0;
```

```sql+sqlite
select
  name,
  id,
  version,
  upgradable_versions
from
  scaleway_mongodb_instance
where
  json_array_length(upgradable_versions) > 0;
```
