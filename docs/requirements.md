# Ingestion CLI

## Overview
A CLI that provides an easy-to-use interface to Pryon's knowledge collection and ingestion flow

## Requirements 
- user must be able to create a new knowledge collection
- When creating a new knowledge collection, user must be able to specify which code_name to use
	- Valid values: Ge, Se, Br
- users must be able to specify individual URLs to add to a collection
- Users must be able to specify root URLs to be added to a collection
	- When users specify a root URL, the CLI must automatically discover all underlying paths under that root and add discovered URLs to the collection.
		- If the target is a standard web URL, discovery may be achieved through a spider/scraping mechanism 
		- If the target is a standard web URL, discovery may also be achieved by discovering site maps at a URL and using that as a map
		- If the connector type represents a file system (such as S3, Sharepoint, etc) then the CLI must be able to detect this situation and automatically discover available files within a provided remote directory structure 
- User must not be required to specify the connector needed to ingest a particular URL
	- User may specify this data
	- CLI must attempt to auto-discover the appropriate connector, in a fashion similar to the admin UI
- 
## Non-functional requirements
- The CLI must provide a terminal UI (TUI) for a person to use 
- The CLI must be written in Golang
- The CLI must use the spf13/cobra and/or spf13/viper library to handle parameters/configuration
- The CLI must use this library to provide TUI functionality - https://github.com/rivo/tview
- The CLI must be configurable, using command-line parameters, environment variables, and a configuration file
## Users 
Must be usable by people

---

**See also:** [design.md](design.md) for architecture and API alignment; [usage.md](usage.md) for how to run memctl.