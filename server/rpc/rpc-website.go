package rpc


import (
	"context"
	"mime"
	"path/filepath"

	consts "github.com/cryptdefender3232/phantom/client/constants"
	"github.com/cryptdefender3232/phantom/protobuf/clientpb"
	"github.com/cryptdefender3232/phantom/protobuf/commonpb"

	"github.com/cryptdefender3232/phantom/server/core"
	"github.com/cryptdefender3232/phantom/server/db"
	"github.com/cryptdefender3232/phantom/server/log"
	"github.com/cryptdefender3232/phantom/server/website"
)

var (
	rpcWebsiteLog = log.NamedLogger("rpc", "website")
)

func (rpc *Server) Websites(ctx context.Context, _ *commonpb.Empty) (*clientpb.Websites, error) {
	websiteNames, err := website.Names()
	if err != nil {
		rpcWebsiteLog.Warnf("Failed to find website %s", err)
		return nil, rpcError(err)
	}
	websites := &clientpb.Websites{Websites: []*clientpb.Website{}}
	for _, name := range websiteNames {
		siteContent, err := website.MapContent(name, false)
		if err != nil {
			rpcWebsiteLog.Warnf("Failed to list website content %s", err)
			continue
		}
		websites.Websites = append(websites.Websites, siteContent)
	}
	return websites, nil
}

func (rpc *Server) WebsiteRemove(ctx context.Context, req *clientpb.Website) (*commonpb.Empty, error) {
	web, err := website.MapContent(req.Name, false)
	if err != nil {
		return nil, rpcError(err)
	}
	for path, content := range web.Contents {
		contentPath := path
		if content.GetPath() != "" {
			contentPath = content.GetPath()
		}

		err := website.RemoveContent(req.Name, contentPath)
		if err != nil {
			rpcWebsiteLog.Errorf("Failed to remove content %s", err)
			return nil, rpcError(err)
		}
	}

	dbWebsite, err := website.WebsiteByName(req.Name)
	if err != nil {
		return nil, rpcError(err)
	}

	err = db.RemoveWebSite(dbWebsite.ID)
	if err != nil {
		return nil, rpcError(err)
	}

	core.EventBroker.Publish(core.Event{
		EventType: consts.WebsiteEvent,
		Data:      []byte(req.Name),
	})

	return &commonpb.Empty{}, nil
}

func (rpc *Server) Website(ctx context.Context, req *clientpb.Website) (*clientpb.Website, error) {
	site, err := website.MapContent(req.Name, false)
	if err != nil {
		return nil, rpcError(err)
	}
	return site, nil
}

func (rpc *Server) WebsiteAddContent(ctx context.Context, req *clientpb.WebsiteAddContent) (*clientpb.Website, error) {

	if 0 < len(req.Contents) {
		for _, content := range req.Contents {
			if content.ContentType == "" {
				content.ContentType = mime.TypeByExtension(filepath.Ext(content.Path))
				if content.ContentType == "" {
					content.ContentType = "text/html; charset=utf-8"
				}
			}

			content.Size = uint64(len(content.Content))
			rpcLog.Infof("Add website content (%s) %s -> %s", req.Name, content.Path, content.ContentType)
			err := website.AddContent(req.Name, content)
			if err != nil {
				rpcWebsiteLog.Errorf("Failed to add content %s", err)
				return nil, rpcError(err)
			}
		}
	} else {
		_, err := website.AddWebsite(req.Name)
		if err != nil {
			return nil, rpcError(err)
		}
	}

	core.EventBroker.Publish(core.Event{
		EventType: consts.WebsiteEvent,
		Data:      []byte(req.Name),
	})

	return website.MapContent(req.Name, true)
}

func (rpc *Server) WebsiteUpdateContent(ctx context.Context, req *clientpb.WebsiteAddContent) (*clientpb.Website, error) {
	dbWebsite, err := website.WebsiteByName(req.Name)
	if err != nil {
		return nil, rpcError(err)
	}
	for _, content := range req.Contents {
		website.AddContent(dbWebsite.Name, content)
	}

	core.EventBroker.Publish(core.Event{
		EventType: consts.WebsiteEvent,
		Data:      []byte(req.Name),
	})

	return website.MapContent(req.Name, false)
}

func (rpc *Server) WebsiteRemoveContent(ctx context.Context, req *clientpb.WebsiteRemoveContent) (*clientpb.Website, error) {
	for _, path := range req.Paths {
		err := website.RemoveContent(req.Name, path)
		if err != nil {
			rpcWebsiteLog.Errorf("Failed to remove content %s", err)
			return nil, rpcError(err)
		}
	}

	core.EventBroker.Publish(core.Event{
		EventType: consts.WebsiteEvent,
		Data:      []byte(req.Name),
	})

	return website.MapContent(req.Name, false)
}
