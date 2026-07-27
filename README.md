# atest-ext-store-ros2

## Introduction
`atest-ext-store-ros2` is an extension for the [linuxsuren/api-testing](https://github.com/linuxsuren/api-testing) project, designed to integrate ROS2 (Robot Operating System 2) as a communication backend for API testing. This extension allows you to publish and subscribe to ROS2 topics as part of your API testing workflows.

## Features
- **ROS2 Integration**: Connect your API testing environment with ROS2.
- **Topic Publish**: Publish messages to ROS2 topics.
- **Topic Subscribe**: Subscribe to ROS2 topics and collect messages.
- **Store Extension**: Use ROS2 as a data source/sink for API testing.

## Getting Started

### Prerequisites
- Go 1.23 or higher
- A running ROS2 environment (or use `ROS_DISCOVERY_SERVER` / `ROS_DOMAIN_ID`)

### Installation
1. Clone the repository:
   ```bash
   git clone https://github.com/linuxsuren/atest-ext-store-ros2.git
   cd atest-ext-store-ros2
   ```
2. Build:
   ```bash
   make build
   ```
3. Install to the atest bin directory:
   ```bash
   make cp
   ```

### Usage

The extension runs as a gRPC server on port 7074 and integrates with the atest framework.

#### Store Configuration
Create a store in atest pointing to this extension. The store configuration supports the following properties:

| Property | Description | Default |
|----------|-------------|---------|
| `domain_id` | ROS2 domain ID | 0 |
| `namespace` | ROS2 node namespace | `/` |
| `node_name` | ROS2 node name | `atest-store-ros2` |
| `host` | ROS2 host address | auto-discovered |

#### Query Operations
- **Subscribe**: Set `query.sql` to the topic name (e.g., `/chatter`) and `query.limit` to the number of messages to collect.
- **Publish**: Set `query.sql` to the topic name and `query.key` to the message data to publish.
