local http = require("http")
local json = require("json")

local url = "http://127.0.0.1:8080/v2/send"

local customEndpointPayload = json.decode(pluginInputData.payload)

local sendEndpointPayload = {
	recipients = {customEndpointPayload.recipient},
	message = customEndpointPayload.message,
	number = pluginInputData.Params.number
}

local encodedSendEndpointPayload = json.encode(sendEndpointPayload)
print(encodedSendEndpointPayload)

local headers = {
	Accept="*/*",
	["Content-Type"]="application/json"
}
-- The REST API requires the bearer token whenever API_TOKEN is set.
local apiToken = os.getenv("API_TOKEN")
if apiToken ~= nil and apiToken ~= "" then
	headers["Authorization"] = "Bearer " .. apiToken
end

response, error_message = http.request("POST", url, {
	timeout="30s",
	headers=headers,
	body=encodedSendEndpointPayload
})

pluginOutputData:SetPayload(response["body"])
pluginOutputData:SetHttpStatusCode(response.status_code)
