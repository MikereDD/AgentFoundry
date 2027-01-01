package main

import "agentfoundry.local/agenttoolkit/internal/platform"

func nativeProcessCollector() platform.ProcessCollector {
	return platform.WindowsProcessCollector{}
}
