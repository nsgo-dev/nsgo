package nsgotest

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/automation"
	"github.com/nsgo-dev/nsgo/internal/devtools"
)

// App tools and resources are registered per graph, and a process may run several. The agent serves them all as one app: a list merges every graph's, and a call or read goes to the graph that registered the name or URI. Where several graphs registered the same one, such as two embedded views of one app, the oldest graph's (the lowest graph number) is the one listed and reached.

// appToolSurface additionally exposes the tools of its graph.
type appToolSurface interface {
	devtools.Surface
	AutomationTools() []automation.AppTool
	CallAutomationToolAsync(context.Context, string, json.RawMessage, func(json.RawMessage, error))
}

// graphSurfaces returns a live surface of type S for each graph, oldest graph first: any of a graph's surfaces reaches what the graph registered.
func graphSurfaces[S devtools.Surface](g *agent) []S {
	g.mu.Lock()
	defer g.mu.Unlock()
	first := map[int]*followed{}
	for key, f := range g.surfaces {
		if _, ok := f.native.(S); !ok || f.closed {
			continue
		}
		if o := first[key.graph]; o == nil || f.seq < o.seq {
			first[key.graph] = f
		}
	}
	out := make([]S, 0, len(first))
	for _, graph := range slices.Sorted(maps.Keys(first)) {
		out = append(out, first[graph].native.(S))
	}
	return out
}

// graphReply is what a graph answered a request with.
type graphReply struct {
	result any
	err    error
}

// onGraph runs start on s's graph goroutine and waits for the reply it is handed. It reports false once ctx ends first.
func onGraph(ctx context.Context, s devtools.Surface, start func(reply func(any, error))) (graphReply, bool) {
	done := make(chan graphReply, 1)
	s.Post(func() {
		if ctx.Err() != nil {
			return
		}
		start(func(result any, err error) {
			if ctx.Err() == nil {
				done <- graphReply{result, err}
			}
		})
	})
	select {
	case r := <-done:
		return r, true
	case <-ctx.Done():
		return graphReply{}, false
	}
}

// appTool lists the tools of every graph, or calls one on the graph goroutine of the graph that registered it.
func (g *agent) appTool(req automation.Request) (any, *automation.Error) {
	list := req.Method == automation.ListAppTools
	surfaces := graphSurfaces[appToolSurface](g)
	if len(surfaces) == 0 {
		if list {
			return []automation.AppTool{}, nil
		}
		return nil, automation.Errorf(automation.UnknownMethod, "no app tool %q", req.Method)
	}

	limit := maxWait
	if list {
		limit = automation.AppToolListTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	timeout := automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
	if list {
		tools := []automation.AppTool{}
		seen := map[string]bool{}
		for _, s := range surfaces {
			r, ok := onGraph(ctx, s, func(reply func(any, error)) { reply(s.AutomationTools(), nil) })
			if !ok {
				return nil, timeout
			}
			for _, tool := range r.result.([]automation.AppTool) {
				if !seen[tool.Name] {
					seen[tool.Name] = true
					tools = append(tools, tool)
				}
			}
		}
		slices.SortFunc(tools, func(a, b automation.AppTool) int { return cmp.Compare(a.Name, b.Name) })
		return tools, nil
	}
	var err error
	for _, s := range surfaces {
		r, ok := onGraph(ctx, s, func(reply func(any, error)) {
			s.CallAutomationToolAsync(ctx, req.Method, req.Params, func(result json.RawMessage, err error) { reply(result, err) })
		})
		if !ok {
			return nil, timeout
		}
		if r.err == nil {
			return r.result, nil
		}
		// Another graph may have registered it.
		if err = r.err; !errors.Is(err, automation.ErrUnknownAppTool) {
			break
		}
	}
	code := automation.Failed
	switch {
	case errors.Is(err, automation.ErrUnknownAppTool):
		code = automation.UnknownMethod
	case errors.Is(err, automation.ErrAppToolInput):
		code = automation.InvalidRequest
	case errors.Is(err, context.DeadlineExceeded):
		code = automation.Timeout
	}
	return nil, automation.Errorf(code, "%v", err)
}

// appResourceSurface additionally exposes the read-only resources of its graph.
type appResourceSurface interface {
	devtools.Surface
	AutomationResources() []automation.AppResource
	ReadAutomationResource(context.Context, string) (automation.AppResourceContent, error)
}

// appResource lists the resources of every graph, or reads one on the graph goroutine of the graph that registered it.
func (g *agent) appResource(req automation.Request) (any, *automation.Error) {
	list := req.Method == automation.ListAppResources
	var params automation.ReadAppResourceParams
	if !list {
		if len(req.Params) == 0 {
			return nil, automation.Errorf(automation.InvalidRequest, "read resource needs a URI")
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return nil, automation.Errorf(automation.InvalidRequest, "%s's params: %v", req.Method, err)
		}
		if params.URI == "" {
			return nil, automation.Errorf(automation.InvalidRequest, "read resource needs a URI")
		}
	}
	surfaces := graphSurfaces[appResourceSurface](g)
	if len(surfaces) == 0 {
		if list {
			return []automation.AppResource{}, nil
		}
		return nil, automation.Errorf(automation.NoMatch, "no app resource %q", params.URI)
	}

	limit := maxWait
	if list {
		limit = automation.AppToolListTimeout
	}
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	timeout := automation.Errorf(automation.Timeout, "%s took longer than %v", req.Method, limit)
	if list {
		resources := []automation.AppResource{}
		seen := map[string]bool{}
		for _, s := range surfaces {
			r, ok := onGraph(ctx, s, func(reply func(any, error)) { reply(s.AutomationResources(), nil) })
			if !ok {
				return nil, timeout
			}
			for _, resource := range r.result.([]automation.AppResource) {
				if !seen[resource.URI] {
					seen[resource.URI] = true
					resources = append(resources, resource)
				}
			}
		}
		slices.SortFunc(resources, func(a, b automation.AppResource) int { return cmp.Compare(a.URI, b.URI) })
		return resources, nil
	}
	var err error
	for _, s := range surfaces {
		r, ok := onGraph(ctx, s, func(reply func(any, error)) { reply(s.ReadAutomationResource(ctx, params.URI)) })
		if !ok {
			return nil, timeout
		}
		if r.err == nil {
			return r.result, nil
		}
		// Another graph may have registered it.
		if err = r.err; !errors.Is(err, automation.ErrUnknownAppResource) {
			break
		}
	}
	code := automation.Failed
	switch {
	case errors.Is(err, automation.ErrUnknownAppResource):
		code = automation.NoMatch
	case errors.Is(err, context.DeadlineExceeded):
		code = automation.Timeout
	}
	return nil, automation.Errorf(code, "%v", err)
}
