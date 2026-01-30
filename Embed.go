package esplugins

import (
	"embed"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

func Embed(name string, fs embed.FS) api.Plugin {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	return api.Plugin{
		Name: name,
		Setup: func(build api.PluginBuild) {
			build.OnResolve(api.OnResolveOptions{Filter: ".*"}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
				if args.Namespace != "file" && args.Namespace != name {
					return api.OnResolveResult{}, nil
				}
				if strings.HasPrefix(args.Path, name) {
					return api.OnResolveResult{Namespace: name, Path: strings.TrimPrefix(args.Path, name+"/")}, nil
				}
				if !strings.HasPrefix(args.Path, ".") {
					return api.OnResolveResult{External: true}, nil
				}
				path := filepath.Join(args.ResolveDir, args.Path)
				if _, err = os.Stat(path); err == nil {
					return api.OnResolveResult{}, nil
				}
				path, err = filepath.Rel(wd, path)
				if err != nil {
					return api.OnResolveResult{}, err
				}
				return api.OnResolveResult{Namespace: name, Path: path}, nil
			})
			build.OnLoad(api.OnLoadOptions{Filter: ".*"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
				if args.Namespace != name {
					return api.OnLoadResult{}, nil
				}
				contents, err := fs.ReadFile(args.Path)
				if err != nil {
					return api.OnLoadResult{}, err
				}
				return api.OnLoadResult{Contents: ToPtr(string(contents)), ResolveDir: path.Dir(args.Path)}, nil
			})
		},
	}
}
