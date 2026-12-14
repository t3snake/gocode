package core

import "time"

// currently contains all hardcoded constants

const StreamTimeout = 5 * time.Minute
const ToolExecutionTimeout = 5 * time.Minute
const JevRequestTimeout = 5 * time.Second

const MessageSizeLimit = 255

const ToolResultLogTruncLimit = 300 // The number of characters after which the log truncates

const JevModelName = "jev-latest"
const JevEndpoint = "https://api.typesafe.ai/v1/systemone"

const LocalLlmEndpoint = "http://localhost:8080/v1"

const ModelName = "system"
