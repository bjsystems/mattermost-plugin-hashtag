# Mattermost Hashtag Plugin

A plugin to collect hashtag in post and show hashtag list and word cloud.

**[Help Wanted](https://github.com/bjsystems/mattermost-plugin-hashtag/issues)**

## Install

1. Go the releases page and download the latest release.
2. On your Mattermost, go to System Console -> Plugin Management and upload it.
3. Start using it!

## Usage

To extract and register hashtag list from existing posts

* On your Mattermost, go to System Console -> Plugins -> Hashtag
* Type "Username and Team Id" and set the "All clear stored Hashtag" option to false and click "Save" button

To add hashtag to posting, do the following:

* When posting by user in Mattermost, automatically register hashtags from posting 

To view your Hashtag list and search Hashtag, do one of the following:

* Click on the button in the channel header to open the Hashtag list in the right sidebar.
* When a user clicks a hashtag from the hashtag list, the system retrieves all posts containing that hashtag in Team

To remove registered Hashtag list:

* On your Mattermost, go to System Console -> Plugins -> Hashtag
* Set the "All clear stored Hashtag" option to false and click "Save" button to apply the changes

## Development

This plugin contains both a server and web app portion. Read our documentation about the [Developer Workflow](https://developers.mattermost.com/integrate/plugins/developer-workflow/) and [Developer Setup](https://developers.mattermost.com/integrate/plugins/developer-setup/) for more information about developing and extending plugins.

### Releasing new versions

The version of a plugin is determined at compile time, automatically populating a `version` field in the [plugin manifest](plugin.json):
* If the current commit matches a tag, the version will match after stripping any leading `v`, e.g. `1.0.0`.
* Otherwise, the version will combine the nearest tag with `git rev-parse --short HEAD`, e.g. `1.0.0+d06e53e1`.
* If there is no version tag, an empty version will be combined with the short hash, e.g. `0.0.0+76081421`.

To disable this behaviour, manually populate and maintain the `version` field.
