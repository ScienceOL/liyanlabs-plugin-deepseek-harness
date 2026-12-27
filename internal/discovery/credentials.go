package discovery

import (
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type CredentialsPresence struct {
	AuthMode               string
	AccountGrantConfigured bool
	APIKeyConfigured       bool
	HasDeepSeekAPIKeyEnv   bool
	CordisPatchPresent     bool
}

func InspectHomeCredentials(homePath string, env EnvSnapshot) CredentialsPresence {
	presence := CredentialsPresence{
		AuthMode: "none",
	}
	if env.HasDeepSeekAPIKeyEnv != nil {
		presence.HasDeepSeekAPIKeyEnv = *env.HasDeepSeekAPIKeyEnv
	} else {
		presence.HasDeepSeekAPIKeyEnv = strings.TrimSpace(os.Getenv("DEEPSEEK_API_KEY")) != ""
	}

	if strings.TrimSpace(homePath) != "" {
		if patchInfo, err := os.Stat(filepath.Join(homePath, "cordis.patch.yml")); err == nil && !patchInfo.IsDir() {
			presence.CordisPatchPresent = true
		}
		inspectCredentialsYAML(filepath.Join(homePath, ".credentials.yaml"), &presence)
	}

	if presence.AccountGrantConfigured {
		presence.AuthMode = "account"
	} else if presence.APIKeyConfigured || presence.HasDeepSeekAPIKeyEnv {
		presence.AuthMode = "api_key"
	} else {
		presence.AuthMode = "none"
	}
	return presence
}

func inspectCredentialsYAML(filePath string, presence *CredentialsPresence) {
	raw, err := os.ReadFile(filePath)
	if err != nil || len(raw) == 0 {
		return
	}
	defer clear(raw)

	var root yaml.Node
	if err := yaml.Unmarshal(raw, &root); err != nil {
		return
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return
	}
	topMap := root.Content[0]
	if topMap == nil || topMap.Kind != yaml.MappingNode {
		return
	}
	recordsNode := findMappingValue(topMap, "records")
	if recordsNode == nil || recordsNode.Kind != yaml.MappingNode {
		return
	}
	for index := 0; index+1 < len(recordsNode.Content); index += 2 {
		keyNode := recordsNode.Content[index]
		entryNode := recordsNode.Content[index+1]
		if keyNode == nil || entryNode == nil || entryNode.Kind != yaml.MappingNode {
			continue
		}
		recordKey := strings.TrimSpace(keyNode.Value)
		kindNode := findMappingValue(entryNode, "kind")
		if kindNode == nil || kindNode.Kind != yaml.ScalarNode {
			continue
		}
		kind := strings.ToLower(strings.TrimSpace(kindNode.Value))
		switch kind {
		case "grant":
			if isInternalInfraGrantKey(recordKey) {
				continue
			}
			presence.AccountGrantConfigured = true
		case "api-key", "api_key":
			presence.APIKeyConfigured = true
		}
	}
}

func isInternalInfraGrantKey(recordKey string) bool {
	normalized := strings.ToLower(strings.TrimSpace(recordKey))
	return normalized == "client-connection/browser-session" || normalized == "deepseek-account-platform/device"
}

func findMappingValue(mapping *yaml.Node, targetKey string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		keyNode := mapping.Content[index]
		valNode := mapping.Content[index+1]
		if keyNode != nil && keyNode.Kind == yaml.ScalarNode && keyNode.Value == targetKey {
			return valNode
		}
	}
	return nil
}
