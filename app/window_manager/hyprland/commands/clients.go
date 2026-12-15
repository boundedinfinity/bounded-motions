package commands

import (
	"fmt"
	"strings"
)

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////
// https://wiki.hypr.land/Configuring/Using-hyprctl/#info

var _ HyprCommand = &Clients{}

type Clients struct{}

func (this Clients) String() string {
	return "clients"
}

func (_ Clients) hyprCommand() HyprCommandType {
	return HyprCommandTypes.Clients
}

// ////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

var _ HyprCommandResult = &ClientResult{}

type ClientResult []*ActiveWindowResult

func (this ClientResult) String() string {
	var ids []string

	for _, window := range this {
		ids = append(ids, window.Id)
	}

	return fmt.Sprintf("windows [%s]", strings.Join(ids, ", "))
}

func (_ ClientResult) hyprCommandResult() {}

func parseClients(input string) (*ClientResult, error) {
	var results ClientResult
	var err error

	windowLineMatch := windowLineRe.FindAllStringSubmatch(input, -1)
	windowMappedMatch := windowMappedRe.FindAllStringSubmatch(input, -1)
	windowHiddenMatch := windowHiddenRe.FindAllStringSubmatch(input, -1)
	windowAtMatch := windowAtRe.FindAllStringSubmatch(input, -1)
	windowSizeMatch := windowSizeRe.FindAllStringSubmatch(input, -1)
	windowWorkspaceMatch := windowWorkspaceRe.FindAllStringSubmatch(input, -1)
	windowFloatingMatch := windowFloatingRe.FindAllStringSubmatch(input, -1)
	windowPseudoMatch := windowPseudoRe.FindAllStringSubmatch(input, -1)
	windowMonitorMatch := windowMonitorRe.FindAllStringSubmatch(input, -1)
	windowClassMatch := windowClassRe.FindAllStringSubmatch(input, -1)
	windowTitleMatch := windowTitleRe.FindAllStringSubmatch(input, -1)
	windowInitialClassMatch := windowInitialClassRe.FindAllStringSubmatch(input, -1)
	windowInitialTitleMatch := windowInitialTitleRe.FindAllStringSubmatch(input, -1)
	windowPidMatch := windowPidRe.FindAllStringSubmatch(input, -1)
	windowXwaylandMatch := windowXwaylandRe.FindAllStringSubmatch(input, -1)
	windowPineedMatch := windowPinnedRe.FindAllStringSubmatch(input, -1)
	windowFullscreenMatch := windowFullscreenRe.FindAllStringSubmatch(input, -1)
	windowFullscreenClientMatch := windowFullscreenClientRe.FindAllStringSubmatch(input, -1)
	windowGroupMatch := windowGroupedRe.FindAllStringSubmatch(input, -1)
	windowTagsMatch := windowTagsRe.FindAllStringSubmatch(input, -1)
	windowSwallowingMatch := windowSwallowingRe.FindAllStringSubmatch(input, -1)
	windowFocusHistoryIdMatch := windowFocusHistoryIdRe.FindAllStringSubmatch(input, -1)
	windowInhibitingIdleMatch := windowInhibitingIdleRe.FindAllStringSubmatch(input, -1)
	windowXdgTagMatch := windowXdgTagRe.FindAllStringSubmatch(input, -1)
	windowXdgDescriptionmatch := windowXdgDescriptionRe.FindAllStringSubmatch(input, -1)

	for i := range windowLineMatch {
		var result ActiveWindowResult

		result.Id = getSubmatch(windowLineMatch[i], 1)
		result.Title = getSubmatch(windowTitleMatch[i], 1)
		result.Mapped = getSubmatchBool(windowMappedMatch[i], 1)
		result.Hidden = getSubmatchBool(windowHiddenMatch[i], 1)
		result.At.X = getSubmatchInt(windowAtMatch[i], 1)
		result.At.Y = getSubmatchInt(windowAtMatch[i], 2)
		result.Size.Height = getSubmatchInt(windowSizeMatch[i], 1)
		result.Size.Width = getSubmatchInt(windowSizeMatch[i], 2)
		result.WorkspaceId = getSubmatch(windowWorkspaceMatch[i], 1)
		result.Floating = getSubmatchBool(windowFloatingMatch[i], 1)
		result.Pseudo = getSubmatchBool(windowPseudoMatch[i], 1)
		result.MonitorId = getSubmatch(windowMonitorMatch[i], 1)
		result.Class = getSubmatch(windowClassMatch[i], 1)
		result.InitialClass = getSubmatch(windowInitialClassMatch[i], 1)
		result.InitialTitle = getSubmatch(windowInitialTitleMatch[i], 1)
		result.Pid = getSubmatchInt(windowPidMatch[i], 1)
		result.Xwayland = getSubmatchInt(windowXwaylandMatch[i], 1)
		result.Pinned = getSubmatchBool(windowPineedMatch[i], 1)
		result.Fullscreen = getSubmatchBool(windowFullscreenMatch[i], 1)
		result.FullscreenClient = getSubmatchInt(windowFullscreenClientMatch[i], 1)
		result.Grouped = getSubmatch(windowGroupMatch[i], 1)
		result.Tags = getSubmatch(windowTagsMatch[i], 1)
		result.Swallowing = getSubmatchBool(windowSwallowingMatch[i], 1)
		result.FocusHistoryId = getSubmatchInt(windowFocusHistoryIdMatch[i], 1)
		result.InhibitingIdle = getSubmatchInt(windowInhibitingIdleMatch[i], 1)
		result.XdgTag = getSubmatch(windowXdgTagMatch[i], 1)
		result.XdgDescription = getSubmatch(windowXdgDescriptionmatch[i], 1)

		results = append(results, &result)
	}

	return &results, err
}
