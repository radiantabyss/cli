package publishers

import (
	"github.com/radiantabyss/cli/src/commands"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/radiantabyss/cli/src/support"
)

// ElectronPublisher mirrors Publishers\ElectronPublisher.
func ElectronPublisher(options *commands.Options) error {
	//set app name
	name := electronPublisherName()

	//set version
	version := electronPublisherVersion()

	//copy installer to cdn folder
	electronPublisherCopyInstaller(name, version)

	//zip and copy asar
	electronPublisherZipAsar()

	//copy and archive new/updated static files
	electronPublisherCopyUpdatedStaticFiles()

	//make filezilla xml files for server upload
	electronPublisherMakeFilezillaXML(name, version)

	return nil
}

var reProductName = regexp.MustCompile(`productName: '(.*)?',`)
var rePackageVersion = regexp.MustCompile(`"version": "(.*)?"`)

func electronPublisherName() string {
	//get app name from vue config
	if m := reProductName.FindStringSubmatch(support.FileGetContents("vue.config.js")); m != nil {
		return m[1]
	}

	return ""
}

func electronPublisherVersion() string {
	//get version from package.json
	if m := rePackageVersion.FindStringSubmatch(support.FileGetContents("package.json")); m != nil {
		return m[1]
	}

	return ""
}

func electronPublisherCopyInstaller(name, version string) {
	archs := []string{"ia32", "x64"}
	for _, arch := range archs {
		suffix := ""
		if arch == "ia32" {
			suffix = "-x32"
		}

		_ = support.CopyRecursive("dist_electron/"+name+" Setup "+version+suffix+".exe",
			"../files_cdn/public/"+name+" Setup "+version+suffix+".exe")
	}
}

func electronPublisherZipAsar() {
	//zip asar
	cwd := support.Cwd()
	_ = os.Chdir(filepath.Join(cwd, "dist_electron/win-unpacked/resources"))
	support.ShellExec("zip -r app.zip app.asar")
	_ = os.Chdir(cwd)

	_ = support.Rename("dist_electron/win-unpacked/resources/app.zip", "../files_cdn/public/app.zip")
}

func electronPublisherCopyUpdatedStaticFiles() {
	_ = os.Mkdir(filepath.Join(support.Cwd(), "latest"), 0777)

	files := support.GetFilesRecursive("updated-static-files")
	for _, file := range files {
		if file == "README.md" {
			continue
		}

		_ = os.MkdirAll(filepath.Dir(filepath.Join(support.Cwd(), "latest", file)), 0777)
		_ = support.CopyRecursive(file, "latest/"+file)
	}

	support.ShellExec("zip -r latest.zip latest")
	_ = support.Rename("latest.zip", "../files_cdn/public/latest.zip")
	support.DeleteRecursive("latest")
}

func electronPublisherMakeFilezillaXML(name, version string) {
	type server struct {
		ip   string
		path string
	}

	var servers []server
	for _, envServer := range strings.Split(os.Getenv("PUBLISHER_SERVERS"), ";") {
		parts := strings.Split(envServer, "::")
		if len(parts) < 2 {
			continue
		}

		servers = append(servers, server{ip: parts[0], path: parts[1]})
	}

	xml := `<?xml version="1.0" encoding="UTF-8"?><FileZilla3 version="3.33.0" platform="windows"><Queue>`

	archs := []string{"ia32", "x64"}
	for i, srv := range servers {
		xml += `<Server>
                <Host>` + srv.ip + `</Host>
                <Port>22</Port><Protocol>1</Protocol>
                <Type>0</Type><User>root</User><Pass encoding="base64"></Pass>
                <Logontype>1</Logontype><TimezoneOffset>0</TimezoneOffset>
                <PasvMode>MODE_DEFAULT</PasvMode><MaximumMultipleConnections>0</MaximumMultipleConnections>
                <EncodingType>Auto</EncodingType><BypassProxy>0</BypassProxy>`

		path := "1 0 "
		for _, segment := range strings.Split(strings.Trim(srv.path, "/"), "/") {
			path += strconv.Itoa(len(segment)) + " " + segment + " "
		}
		path = strings.TrimSpace(path)

		for _, arch := range archs {
			suffix := ""
			if arch == "ia32" {
				suffix = "-x32"
			}

			xml += `<File>
                <LocalFile>` + support.Cwd() + `/../files_cdn/public/` + name + ` Setup ` + version + suffix + `.exe</LocalFile>
                <RemoteFile>` + name + ` Setup ` + version + suffix + `.exe</RemoteFile>
                <RemotePath>` + path + `</RemotePath>
                <Download>0</Download><DataType>1</DataType></File>`
		}

		if i == 0 {
			xml += `<File>
                    <LocalFile>` + support.Cwd() + `/../files_cdn/public/app.zip</LocalFile>
                    <RemoteFile>app.zip</RemoteFile>
                    <RemotePath>` + path + `</RemotePath>
                    <Download>0</Download><DataType>1</DataType></File>`

			xml += `<File>
                    <LocalFile>` + support.Cwd() + `/../files_cdn/public/latest.zip</LocalFile>
                    <RemoteFile>latest.zip</RemoteFile>
                    <RemotePath>` + path + `</RemotePath>
                    <Download>0</Download><DataType>1</DataType></File>`
		}

		xml += `</Server>`
	}

	xml += `</Queue></FileZilla3>`
	_ = support.FilePutContents("../filezilla.xml", xml)
}
