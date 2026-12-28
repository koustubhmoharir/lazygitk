package theme

import "strings"

// FileKind is the broad kind of file that an extension says a file is. The extension of a file
// name has its kind's colour (see PathStyles), so that the kinds stand out in a list. The kinds
// and their extensions are those of termex's file lists (FileCategories in the cmdr repository).
type FileKind int

const (
	// FileKindOther is an extension that no kind lists, or no extension at all.
	FileKindOther FileKind = iota
	// FileKindScript is scripts and programs.
	FileKindScript
	// FileKindCode is source code and markup.
	FileKindCode
	// FileKindProject is solution, project and build files.
	FileKindProject
	// FileKindText is plain and marked-up text.
	FileKindText
	// FileKindDocument is binary documents, such as office files and e-books.
	FileKindDocument
	// FileKindData is data and configuration.
	FileKindData
	// FileKindMedia is images, audio, video and fonts.
	FileKindMedia
	// FileKindArchive is archives, packages and disk images.
	FileKindArchive
	// FileKindGenerated is build output, logs and temporary files.
	FileKindGenerated

	// fileKindCount is the number of kinds, for arrays indexed by kind.
	fileKindCount
)

// fileKindExtensions lists the extensions of each kind, without their dots and in lower case,
// separated by spaces.
var fileKindExtensions = [fileKindCount]string{
	FileKindScript: "sh bash zsh fish ps1 psm1 psd1 bat cmd vbs applescript awk exe com msi msix appx appimage",
	FileKindCode: "cs csx vb fs fsx fsi c h cpp cc cxx hpp hxx m mm java kt kts scala sc groovy go rs py pyi ipynb rb erb php pl pm lua js mjs cjs jsx ts mts cts " +
		"tsx vue svelte dart swift ex exs erl hrl hs elm clj cljs cljc jl r sql pgsql psql html htm xhtml css scss sass less hbs cshtml razor xaml axaml " +
		"tf bicep vim proto graphql asm s zig nim",
	FileKindProject: "csproj vbproj fsproj vcxproj shproj sqlproj proj pbxproj sln slnx slnf props targets filters user suo ruleset gradle cmake mk iml gemspec cabal " +
		"rproj code-workspace sublime-project sublime-workspace",
	FileKindText:     "md markdown mdown mkd adoc asciidoc asc rst txt text tex rmd org srt patch diff",
	FileKindDocument: "pdf doc docx docm dot dotx xls xlsx xlsm xlsb xlt xltx ppt pptx pptm pps ppsx pot potx odt ods odp rtf epub mobi djvu chm one vsd vsdx",
	FileKindData: "json jsonc json5 jsonl ndjson yaml yml toml xml xsd dtd xsl xslt resx plist csv tsv tab ini cfg conf config properties settings env reg " +
		"editorconfig tfvars xshd sqlite sqlite3 db mdb accdb mdf ldf parquet avro",
	FileKindMedia: "png jpg jpeg gif bmp ico cur tif tiff webp avif heic svg psd raw dng eps exr dds mp3 flac m4a wma aiff wav aac opus ogg mp4 mkv webm avi mov " +
		"wmv flv mpg mpeg m4v ogv vob ttf otf ttc woff woff2 eot",
	FileKindArchive:   "zip 7z rar tar gz tgz bz2 tbz tbz2 xz txz zst tzst br lz4 jar war nupkg snupkg vsix whl deb rpm apk iso img vhd vhdx vmdk cab",
	FileKindGenerated: "dll so dylib lib a o obj pdb class pyc pyo wasm map log lock tmp temp bak cache tsbuildinfo",
}

// fileKindsByExtension has the kind of each listed extension, with its dot.
var fileKindsByExtension = func() map[string]FileKind {
	kinds := map[string]FileKind{}
	for kind, extensions := range fileKindExtensions {
		for _, extension := range strings.Fields(extensions) {
			kinds["."+extension] = FileKind(kind)
		}
	}
	return kinds
}()

// FileKindOf returns the kind of an extension, given with its dot, such as ".go". Case doesn't
// matter.
func FileKindOf(extension string) FileKind {
	return fileKindsByExtension[strings.ToLower(extension)]
}

// ExtensionOf returns the extension of a file name, without its folders: its last dot and what
// follows. A name that is only an extension, such as ".gitignore", has none, since the whole of
// it is the name; nor has a name that ends in a dot.
func ExtensionOf(name string) string {
	dot := strings.LastIndexByte(name, '.')
	if dot <= 0 || dot == len(name)-1 {
		return ""
	}
	return name[dot:]
}
