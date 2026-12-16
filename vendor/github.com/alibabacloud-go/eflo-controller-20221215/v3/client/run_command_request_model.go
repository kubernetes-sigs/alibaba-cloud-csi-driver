// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRunCommandRequest interface {
	dara.Model
	String() string
	GoString() string
	SetClientToken(v string) *RunCommandRequest
	GetClientToken() *string
	SetCommandContent(v string) *RunCommandRequest
	GetCommandContent() *string
	SetCommandId(v string) *RunCommandRequest
	GetCommandId() *string
	SetContentEncoding(v string) *RunCommandRequest
	GetContentEncoding() *string
	SetDescription(v string) *RunCommandRequest
	GetDescription() *string
	SetEnableParameter(v bool) *RunCommandRequest
	GetEnableParameter() *bool
	SetFrequency(v string) *RunCommandRequest
	GetFrequency() *string
	SetLauncher(v string) *RunCommandRequest
	GetLauncher() *string
	SetName(v string) *RunCommandRequest
	GetName() *string
	SetNodeIdList(v []*string) *RunCommandRequest
	GetNodeIdList() []*string
	SetParameters(v map[string]interface{}) *RunCommandRequest
	GetParameters() map[string]interface{}
	SetRepeatMode(v string) *RunCommandRequest
	GetRepeatMode() *string
	SetTerminationMode(v string) *RunCommandRequest
	GetTerminationMode() *string
	SetTimeout(v int32) *RunCommandRequest
	GetTimeout() *int32
	SetUsername(v string) *RunCommandRequest
	GetUsername() *string
	SetWorkingDir(v string) *RunCommandRequest
	GetWorkingDir() *string
}

type RunCommandRequest struct {
	// The client token that is used to ensure the idempotence of the request. You can use the client to generate the value, but you must make sure that the value is unique among different requests. The token can contain only ASCII characters and cannot exceed 64 characters in length. For more information, see How to ensure idempotence.
	//
	// example:
	//
	// 123e4567-e89b-12d3-a456-426655440000
	ClientToken *string `json:"ClientToken,omitempty" xml:"ClientToken,omitempty"`
	// The content of the command. Take note of the following items:
	//
	// - If you set `EnableParameter` to `true`, custom parameters are enabled in the command content.
	//
	// - Custom parameters are enclosed in `{{}}`. Spaces and line breaks before and after the parameter names in `{{}}` are ignored.
	//
	// - You can specify up to 20 custom parameters.
	//
	// - A custom parameter name can contain only letters, digits, hyphens (-), and underscores (_). The parameter name is not case-sensitive.
	//
	// - A custom parameter name cannot exceed 64 bytes in length.
	//
	// example:
	//
	// ZWNobyAxMjM=
	CommandContent *string `json:"CommandContent,omitempty" xml:"CommandContent,omitempty"`
	// The ID of the command.
	//
	// example:
	//
	// c-e996287206324975b5fbe1d***
	CommandId *string `json:"CommandId,omitempty" xml:"CommandId,omitempty"`
	// The encoding format of the script content. Valid values:
	//
	// - PlainText: The content is not encoded and is transmitted in plaintext.
	//
	// - Base64: The content is Base64-encoded.
	//
	// Default value: PlainText. If you specify an invalid value, the value is processed as PlainText.
	//
	// example:
	//
	// Base64
	ContentEncoding *string `json:"ContentEncoding,omitempty" xml:"ContentEncoding,omitempty"`
	// The description of the command.
	//
	// example:
	//
	// testDescription
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// Specifies whether the command contains custom parameters.
	//
	// Default value: false.
	//
	// example:
	//
	// false
	EnableParameter *bool `json:"EnableParameter,omitempty" xml:"EnableParameter,omitempty"`
	// The schedule for executing the command. Three scheduling methods are supported: execution at fixed intervals (based on Rate expressions), one-time execution at a specified time, and clock-based scheduled execution (based on Cron expressions).
	//
	// - Execution at fixed intervals: Uses a Rate expression to execute the command at a specified interval. The interval can be specified in seconds (s), minutes (m), hours (h), or days (d). This method is suitable for scenarios where tasks are executed at fixed intervals. The format is `rate(<interval value><interval unit>)`. For example, to execute the command every 5 minutes, use `rate(5m)`. Limits on fixed-interval execution:
	//
	//     - The interval cannot exceed 7 days or be less than 60 seconds, and must be greater than the timeout period of the scheduled task.
	//
	//     - The execution interval is based only on the fixed frequency and is independent of the actual time required to execute the task. For example, if you set the interval to 5 minutes and the task takes 2 minutes to complete, the next execution starts 3 minutes after the task is completed.
	//
	//     - The task is not executed immediately upon creation. For example, if you set the interval to 5 minutes, the command is not executed immediately when the task is created. Instead, the first execution starts 5 minutes after the task is created.
	//
	//
	//
	// - One-time execution at a specified time: Executes the command once at the specified time zone and time. The format is `at(yyyy-MM-dd HH:mm:ss <time zone>)`. If you do not specify a time zone, the UTC time zone is used by default. The time zone supports the following three formats: Full name of the time zone, such as Asia/Shanghai and America/Los_Angeles. Offset of the time zone from Greenwich Mean Time (GMT), such as GMT+8:00 and GMT-7:00. When you use the GMT format, leading zeros are not supported for the hour. Time zone abbreviation: Only UTC is supported.
	//
	// For example, to execute the command once at 13:15:30 on June 6, 2022 in the Asia/Shanghai time zone, use `at(2022-06-06 13:15:30 Asia/Shanghai)`. To execute the command once at 13:15:30 on June 6, 2022 in the GMT-7:00 time zone, use `at(2022-06-06 13:15:30 GMT-7:00)`.
	//
	// - Clock-based scheduled execution (based on Cron expressions): Uses a Cron expression to execute the command on a schedule. The format is `<seconds> <minutes> <hours> <day of month> <month> <day of week> <year (optional)> <time zone>`, which is `<Cron expression> <time zone>`. The execution time is calculated based on the Cron expression in the specified time zone. If you do not specify a time zone, the system time zone of the instance where the scheduled task runs is used by default. For more information about Cron expressions, see Cron expressions. The time zone supports the following three formats:
	//
	//     - Full name of the time zone, such as Asia/Shanghai and America/Los_Angeles.
	//
	//     - Offset of the time zone from GMT, such as GMT+8:00 and GMT-7:00. When you use the GMT format, leading zeros are not supported for the hour.
	//
	//     - Time zone abbreviation: Only UTC is supported.
	//
	//     For example, to execute the command once at 10:15 every day in 2022 in the Asia/Shanghai time zone, use `0 15 10 ? 	- 	- 2022 Asia/Shanghai`. To execute the command every 30 minutes from 10:00 to 11:30 every day in 2022 in the GMT+8:00 time zone, use `0 0/30 10-11 	- 	- ? 2022 GMT+8:00`. To execute the command every 5 minutes from 14:00 to 14:55 every day in October every two years starting from 2022 in the UTC time zone, use `0 0/5 14 	- 10 ? 2022/2 UTC`.
	Frequency *string `json:"Frequency,omitempty" xml:"Frequency,omitempty"`
	// The launcher for script execution. The size cannot exceed 1 KB.
	//
	// example:
	//
	// python3 -u {{ACS::ScriptFileName|Ext(".py")}}
	Launcher *string `json:"Launcher,omitempty" xml:"Launcher,omitempty"`
	// The name of the command.
	//
	// example:
	//
	// testName
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The list of nodes. Array length: 1 to 100. The node IDs must belong to created Lingjun nodes. You can call the ListClusterNodes or ListFreeNodes operation to query the node IDs.
	NodeIdList []*string `json:"NodeIdList,omitempty" xml:"NodeIdList,omitempty" type:"Repeated"`
	// The key-value pairs of custom parameters that are passed when the command is executed, if the command contains custom parameters. For example, if the command content is `echo {{name}}`, you can pass the key-value pair `{"name":"Jack"}` by using the `Parameter` parameter. The custom parameter automatically replaces the variable `name`, generating a new command `echo Jack` to be executed.
	//
	// You can specify 0 to 10 custom parameters. Take note of the following items:
	//
	// - The key cannot be an empty string and can contain up to 64 characters.
	//
	// - The value can be an empty string.
	//
	// - After the custom parameters and the original command content are Base64-encoded, if you save the command, the size of the Base64-encoded command content cannot exceed 18 KB. If you do not save the command, the size cannot exceed 24 KB. You can use `KeepCommand` to specify whether to retain the command.
	//
	// - The set of custom parameter names must be a subset of the parameter set defined when the command is created. For parameters that are not passed, you can use empty strings.
	//
	// Default value: empty. An empty value indicates that this parameter is not specified and custom parameters are disabled.
	//
	// example:
	//
	// {"name":"Jack", "accessKey":"LTAI***********"}
	Parameters map[string]interface{} `json:"Parameters,omitempty" xml:"Parameters,omitempty"`
	// The execution mode of the command. Valid values:
	//
	// - Once: Executes the command immediately.
	//
	// - Period: Executes the command on a schedule. If you set this parameter to `Period`, you must also specify the `Frequency` parameter.
	//
	// - NextRebootOnly: Automatically executes the command the next time the instance starts.
	//
	// - EveryReboot: Automatically executes the command every time the instance starts.
	//
	// Default value:
	//
	// - If you do not specify the `Frequency` parameter, the default value is `Once`.
	//
	// - If you specify the `Frequency` parameter, the value is processed as `Period` regardless of whether this parameter is specified.
	//
	// example:
	//
	// Once
	RepeatMode *string `json:"RepeatMode,omitempty" xml:"RepeatMode,omitempty"`
	// The mode used when the task is stopped manually or interrupted due to an execution timeout. Valid values:
	//
	// Process: Stops the current script process.
	//
	// ProcessTree: Stops the current process tree, which is the collection of the script process and all child processes created by it.
	//
	// example:
	//
	// ProcessTree
	TerminationMode *string `json:"TerminationMode,omitempty" xml:"TerminationMode,omitempty"`
	// The timeout period for executing the command, in seconds. A timeout occurs when the command cannot be executed due to process issues, missing modules, or missing Cloud Assistant Agent. After a timeout, the command process is forcibly terminated. Default value: 60.
	//
	// example:
	//
	// 3600
	Timeout *int32 `json:"Timeout,omitempty" xml:"Timeout,omitempty"`
	// The name of the user that executes the command on the instance. The name cannot exceed 255 characters in length.
	//
	// For Linux instances, the default user is root.
	//
	// example:
	//
	// root
	Username *string `json:"Username,omitempty" xml:"Username,omitempty"`
	// You can customize the execution path of the command. Default paths:
	//
	// Linux instances: The default execution path is the `/home` directory of the root user.
	//
	// example:
	//
	// /home/user
	WorkingDir *string `json:"WorkingDir,omitempty" xml:"WorkingDir,omitempty"`
}

func (s RunCommandRequest) String() string {
	return dara.Prettify(s)
}

func (s RunCommandRequest) GoString() string {
	return s.String()
}

func (s *RunCommandRequest) GetClientToken() *string {
	return s.ClientToken
}

func (s *RunCommandRequest) GetCommandContent() *string {
	return s.CommandContent
}

func (s *RunCommandRequest) GetCommandId() *string {
	return s.CommandId
}

func (s *RunCommandRequest) GetContentEncoding() *string {
	return s.ContentEncoding
}

func (s *RunCommandRequest) GetDescription() *string {
	return s.Description
}

func (s *RunCommandRequest) GetEnableParameter() *bool {
	return s.EnableParameter
}

func (s *RunCommandRequest) GetFrequency() *string {
	return s.Frequency
}

func (s *RunCommandRequest) GetLauncher() *string {
	return s.Launcher
}

func (s *RunCommandRequest) GetName() *string {
	return s.Name
}

func (s *RunCommandRequest) GetNodeIdList() []*string {
	return s.NodeIdList
}

func (s *RunCommandRequest) GetParameters() map[string]interface{} {
	return s.Parameters
}

func (s *RunCommandRequest) GetRepeatMode() *string {
	return s.RepeatMode
}

func (s *RunCommandRequest) GetTerminationMode() *string {
	return s.TerminationMode
}

func (s *RunCommandRequest) GetTimeout() *int32 {
	return s.Timeout
}

func (s *RunCommandRequest) GetUsername() *string {
	return s.Username
}

func (s *RunCommandRequest) GetWorkingDir() *string {
	return s.WorkingDir
}

func (s *RunCommandRequest) SetClientToken(v string) *RunCommandRequest {
	s.ClientToken = &v
	return s
}

func (s *RunCommandRequest) SetCommandContent(v string) *RunCommandRequest {
	s.CommandContent = &v
	return s
}

func (s *RunCommandRequest) SetCommandId(v string) *RunCommandRequest {
	s.CommandId = &v
	return s
}

func (s *RunCommandRequest) SetContentEncoding(v string) *RunCommandRequest {
	s.ContentEncoding = &v
	return s
}

func (s *RunCommandRequest) SetDescription(v string) *RunCommandRequest {
	s.Description = &v
	return s
}

func (s *RunCommandRequest) SetEnableParameter(v bool) *RunCommandRequest {
	s.EnableParameter = &v
	return s
}

func (s *RunCommandRequest) SetFrequency(v string) *RunCommandRequest {
	s.Frequency = &v
	return s
}

func (s *RunCommandRequest) SetLauncher(v string) *RunCommandRequest {
	s.Launcher = &v
	return s
}

func (s *RunCommandRequest) SetName(v string) *RunCommandRequest {
	s.Name = &v
	return s
}

func (s *RunCommandRequest) SetNodeIdList(v []*string) *RunCommandRequest {
	s.NodeIdList = v
	return s
}

func (s *RunCommandRequest) SetParameters(v map[string]interface{}) *RunCommandRequest {
	s.Parameters = v
	return s
}

func (s *RunCommandRequest) SetRepeatMode(v string) *RunCommandRequest {
	s.RepeatMode = &v
	return s
}

func (s *RunCommandRequest) SetTerminationMode(v string) *RunCommandRequest {
	s.TerminationMode = &v
	return s
}

func (s *RunCommandRequest) SetTimeout(v int32) *RunCommandRequest {
	s.Timeout = &v
	return s
}

func (s *RunCommandRequest) SetUsername(v string) *RunCommandRequest {
	s.Username = &v
	return s
}

func (s *RunCommandRequest) SetWorkingDir(v string) *RunCommandRequest {
	s.WorkingDir = &v
	return s
}

func (s *RunCommandRequest) Validate() error {
	return dara.Validate(s)
}
