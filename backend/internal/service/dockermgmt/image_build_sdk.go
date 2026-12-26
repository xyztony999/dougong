package dockermgmt

import (
	"archive/tar"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/docker/docker/api/types"
	"github.com/docker/docker/client"
	"github.com/dougong/dougong/backend/internal/i18n"
)

// sdkImageBuilder 用 Docker Engine API 客户端执行 build。和守护进程网关同一套客户端库，
// 不推送到仓库。
type sdkImageBuilder struct{}

func (sdkImageBuilder) BuildImage(ctx context.Context, dir string, tags []string) (string, string, error) {
	tarPath, err := tarBuildContext(ctx, dir)
	if err != nil {
		return "", "", err
	}
	defer os.Remove(tarPath)
	body, err := os.Open(tarPath)
	if err != nil {
		return "", "", err
	}
	defer body.Close()
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return "", "", fmt.Errorf(i18n.T(ctx,
			"连接 Docker 失败: %v", "Failed to connect to Docker: %v"), err)
	}
	defer cli.Close()
	resp, err := cli.ImageBuild(ctx, body, types.ImageBuildOptions{
		Tags:       tags,
		Dockerfile: "Dockerfile",
		Remove:     true,
	})
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()
	return readBuildLog(resp.Body)
}

func tarBuildContext(ctx context.Context, root string) (string, error) {
	f, err := os.CreateTemp("", "dougong-image-build-*.tar")
	if err != nil {
		return "", err
	}
	name := f.Name()
	tw := tar.NewWriter(f)
	walkErr := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = rel
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rf, err := os.Open(p)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(tw, rf)
		rf.Close()
		return copyErr
	})
	closeErr := tw.Close()
	fileErr := f.Close()
	if walkErr != nil {
		os.Remove(name)
		return "", walkErr
	}
	if closeErr != nil || fileErr != nil {
		os.Remove(name)
		return "", errors.New(i18n.T(ctx,
			"打包构建目录失败", "Failed to package build context"))
	}
	return name, nil
}

type buildLogLine struct {
	Stream string `json:"stream"`
	Error  string `json:"error"`
	Aux    struct {
		ID string `json:"ID"`
	} `json:"aux"`
}

func readBuildLog(r io.Reader) (string, string, error) {
	var log bytes.Buffer
	var imageID string
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	var buildErr string
	for sc.Scan() {
		line := sc.Bytes()
		var msg buildLogLine
		if json.Unmarshal(line, &msg) != nil {
			log.Write(line)
			log.WriteByte('\n')
			continue
		}
		if msg.Stream != "" {
			log.WriteString(msg.Stream)
		}
		if msg.Aux.ID != "" {
			imageID = msg.Aux.ID
		}
		if msg.Error != "" {
			buildErr = msg.Error
			log.WriteString(msg.Error)
			log.WriteByte('\n')
		}
	}
	if err := sc.Err(); err != nil {
		return imageID, log.String(), err
	}
	if buildErr != "" {
		return imageID, log.String(), fmt.Errorf("%s", strings.TrimSpace(buildErr))
	}
	return imageID, log.String(), nil
}
