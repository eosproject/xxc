package hyper

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"os"
// 	"path/filepath"

// 	"github.com/eosproject/xxc/internal/helpers"
// )

// type File struct {
// 	Path string
// }

// type Package struct {
// 	FQPN string
// 	Path string
// }

// type PackageMetadata struct {
// 	Package string `json:"package"`
// }

// type PackageIntrospection struct {
// 	md PackageMetadata
// }

// func Load(ctx context.Context, dir string) (pi *PackageIntrospection, err error) {
// 	dir = filepath.Clean(dir)
// 	helpers.WithContext(ctx, func() (err error) {
// 		pi, err = introspect(dir)
// 		return err //nolint:wrapcheck
// 	})

// 	return pi, err // nolint:wrapcheck
// }

// func introspect(dir string) (pi *PackageIntrospection, err error) {
// 	mdfile := dir + "/" + "xx.json"
// 	file, err := os.Open(mdfile)
// 	if err != nil {
// 		return nil, fmt.Errorf("open metadata file: %w", err)
// 	}
// 	defer helpers.DeferError(file.Close, &err)

// 	var pm PackageMetadata
// 	if err = json.NewDecoder(file).Decode(&pm); err != nil {
// 		return nil, fmt.Errorf("decode json metadata: %w", err)
// 	}

// 	return nil
// }
