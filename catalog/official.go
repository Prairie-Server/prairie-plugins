package catalog

import "fmt"

// officialPluginRepos binds each official plugin ID to the one GitHub
// repository, in owner/name form, allowed to publish it. Every plugin
// repository holds a token that can dispatch a catalog update, so without this
// binding one compromised repository could overwrite another plugin's entry.
//
// Prairie server keeps its own copy of this table; add a first-party plugin to
// both.
var officialPluginRepos = map[string]string{
	"prairie.audiobook-metadata":    "Prairie-Server/prairie-plugin-metadata-audiobook",
	"prairie.auth.ldap":             "Prairie-Server/prairie-plugin-auth-ldap",
	"prairie.auth.oidc":             "Prairie-Server/prairie-plugin-auth-oidc",
	"prairie.autoscan.arr":          "Prairie-Server/prairie-plugin-autoscan-arr",
	"prairie.ebook-metadata":        "Prairie-Server/prairie-plugin-metadata-ebook",
	"prairie.manga-metadata":        "Prairie-Server/prairie-plugin-metadata-manga",
	"prairie.mdblist":               "Prairie-Server/prairie-plugin-metadata-mdblist",
	"prairie.requests.arr":          "Prairie-Server/prairie-plugin-requests-arr",
	"prairie.requests.seerr":        "Prairie-Server/prairie-plugin-requests-seerr",
	"prairie.sportarr":              "Prairie-Server/prairie-plugin-metadata-sportarr",
	"prairie.theintrodb":            "Prairie-Server/prairie-plugin-markers-theintrodb",
	"prairie.tmdb":                  "Prairie-Server/prairie-plugin-metadata-tmdb",
	"prairie.tvdb":                  "Prairie-Server/prairie-plugin-metadata-tvdb",
	"prairie.watchprovider.floppy":  "Prairie-Server/prairie-plugin-watchprovider-floppy",
	"prairie.watchprovider.mdblist": "Prairie-Server/prairie-plugin-watchprovider-mdblist",
	"prairie.watchprovider.simkl":   "Prairie-Server/prairie-plugin-watchprovider-simkl",
	// The repository is archived and the plugin is not in the catalog. The ID
	// stays bound so no other repository can publish under it.
	"prairie.watchprovider.trakt": "Prairie-Server/prairie-plugin-watchprovider-trakt",
}

// CheckOfficialRepo refuses a plugin ID that is not official, or one published
// from a repository other than the one bound to it.
func CheckOfficialRepo(pluginID, repo string) error {
	allowed, ok := officialPluginRepos[pluginID]
	if !ok {
		return fmt.Errorf("plugin %q is not in the official plugin table", pluginID)
	}
	if repo != allowed {
		return fmt.Errorf("plugin %q must be published from %s, not %s", pluginID, allowed, repo)
	}
	return nil
}

// OfficialPluginID returns the plugin ID bound to repo, or an error when repo
// publishes no official plugin. The comparison is exact.
func OfficialPluginID(repo string) (string, error) {
	for pluginID, allowed := range officialPluginRepos {
		if repo == allowed {
			return pluginID, nil
		}
	}
	return "", fmt.Errorf("repository %s does not publish an official plugin", repo)
}
