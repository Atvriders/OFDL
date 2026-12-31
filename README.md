# OFDL

`ofdl` is a CLI application written in Golang.

It facilitates authentication, stores metadata in `ofdl.sqlite`, sends downloads
to [Aria2](https://aria2.github.io/) (or downloads directly to disk), and
organizes media in [Stash](https://stashapp.cc/).

This is a modified copy of [ofdl/ofdl](https://github.com/ofdl/ofdl), which
stopped working when OnlyFans and Chrome changed. See
[what's different](#changes-from-the-original).

## Download

Get the file for your system from the
[latest release](https://github.com/Atvriders/OFDL/releases/latest):

| System | File |
| --- | --- |
| Windows | `OFDL_windows_amd64.zip` |
| Windows on Arm | `OFDL_windows_arm64.zip` |
| Mac with Apple silicon | `OFDL_darwin_arm64.tar.gz` |
| Mac with Intel | `OFDL_darwin_amd64.tar.gz` |
| Linux | `OFDL_linux_amd64.tar.gz` |
| Linux on Arm | `OFDL_linux_arm64.tar.gz` |

The programs aren't signed, so Windows or macOS may warn you the first time you
run one.

### Quick start on Windows

Unzip the file, open PowerShell in that folder, and run:

```powershell
.\ofdl config init
.\ofdl config set chromium.exec "C:\Program Files\Google\Chrome\Application\chrome.exe"
.\ofdl config set chromium.profile "$PWD\chrome"
.\ofdl auth
.\ofdl scrape subs
.\ofdl subs
.\ofdl scrape
.\ofdl download
```

`ofdl auth` opens a Chrome window where you log in to OnlyFans. It then saves
your login in `ofdl.yaml`. Keep that file private: anyone who has it can use your
account.

`ofdl scrape subs` gets the list of users you're subscribed to, and `ofdl subs`
lets you [pick the ones you want](#picking-users). Skip these two to download
everyone.

Media is saved in the `downloads` folder. You can
[change the folder](#local), or keep
[videos and pictures apart](#separate-folders-for-videos-and-pictures).

## Setup

### Scraping

0. Initialize the configuration file at `ofdl.yaml`:
   ```bash
   ofdl config init
   ```
   > Any subsequent `odfl config` commands in this documentation can be omitted
   > in favor of editing the `ofdl.yaml` file directly, if you're comfortable
   > editing a YAML file.
0. Navigate to `chrome://version/` in your favorite flavor of Chromium.
0. Copy the "Executable Path". Paste it in `chromium.exec`:
   ```bash
   ofdl config set chromium.exec "/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"
   ```
0. Copy the "Profile Path". Paste it in `chromium.profile`:
   ```bash
   ofdl config set chromium.profile "$HOME/Library/Application Support/BraveSoftware/Brave-Browser/Default"
   ```
0. Exit all instances of Chromium, then run the auth helper:
   ```bash
   ofdl auth
   ```
   Log in, then the browser window will close. This will extract the session
   details and appropriately update your `ofdl.yaml` config file. You can now
   re-open Chromium like normal.

### Downloading

#### Local

OFDL can save downloads directly to disk. You can customize the path where media
is saved to:

```bash
ofdl config set downloads.downloader local
ofdl config set downloads.local.root $HOME/Downloads
```

#### Aria2

OFDL can delegate downloads to Aria2. To run Aria2 in Docker, try this:

```yaml
mkdir downloads
docker run -d \
   --name aria2-pro \
   --restart unless-stopped \
   --log-opt max-size=1m \
   -e PUID=$UID \
   -e PGID=$GID \
   -e UMASK_SET=022 \
   -e RPC_SECRET=secret \
   -e RPC_PORT=6800 \
   -p 6800:6800 \
   -e LISTEN_PORT=6888 \
   -p 6888:6888 \
   -p 6888:6888/udp \
   -v $PWD/downloads:/downloads \
   p3terx/aria2-pro
```

The default config will work out of the box with this container, however you
can configure your own aria2 server:

```bash
ofdl config set downloads.downloader aria2
ofdl config set downloads.aria2.address ws://aria2:6800/jsonrpc
ofdl config set downloads.aria2.secret my-super-notasecret
ofdl config set downloads.aria2.root /mnt/data
```

If Aria2 is running on Windows, specify the platform and use a Windows-style
root directory:

```bash
ofdl config set downloads.aria2.platform windows
ofdl config set downloads.aria2.root "D:\Downloads"
```

### Organizing

If you run your own Stash server, OFDL can assign a Studio and Performer, as
well as other post metadata. Just configure your stash server address and a
corresponding Studio ID:

```bash
ofdl config set stash.address http://stash:9999/graphql
ofdl config set stash.studio_id 1
```

> Note: API authentication is not yet supported.

## Usage

You can add `--help` to any command for more information. For example,
`ofdl --help`.

You can check database statistics by running `ofdl stats`.

### Scraping

0. Scrape subscriptions:
   ```bash
   ofdl scrape subscriptions
   ```
0. [Pick which users](#picking-users) to scrape and download:
   ```bash
   ofdl subscriptions
   ```
0. Scrape media posts:
   ```bash
   ofdl scrape media-posts
   ```
0. Scrape messages:
   ```bash
   ofdl scrape messages
   ```
0. Or, now that you're familiar with it, just scrape both:
   ```bash
   ofdl scrape
   ```

### Picking users

After `ofdl scrape subs`, open the list of users with `ofdl subs`:

```
Pick which users to scrape and download:

> [X] anna (Anna)
  [ ] bea (Bea)
  [X] cleo (Cleo)

2 of 3 picked
up/down: move   space: pick or drop   a: all   n: none   q: done
```

Every change is saved right away. Only picked users are scraped and downloaded.
New subscriptions are picked until you drop them.

To scrape or download certain users just once, whether they're picked or not,
name them instead:

```bash
ofdl scrape --user anna,bea
ofdl download --user anna,bea
```

### Downloading

0. Optionally adjust your "batch size", which specifies how many undownloaded
   media are queued for download.
   ```bash
   ofdl config set downloads.batch-size 50
   ```
0. Download up to 1,000 undownloaded post media:
   ```bash
   ofdl download media-posts
   ```
0. Download up to 1,000 undownloaded message media:
   ```bash
   ofdl download messages
   ```
0. Or, now that you're familiar with it, download up to 1,000 of each:
   ```bash
   ofdl download
   ```

OFDL downloads videos and pictures in full size, not the smaller copies that
OnlyFans also has. There is no such file for media that is locked or
copy-protected, so that is skipped.

### Separate folders for videos and pictures

Every post and message gets a folder of its own. To put all videos of a user in
one folder and all pictures in another instead:

```bash
ofdl sort
```

This moves the files you have already downloaded, and sets
`downloads.sort-by-type` to `true` so that later downloads go to the same
folders:

| `sort-by-type` | Where files go |
| --- | --- |
| `false` | `downloads/anna/posts/123/abc.jpg`<br>`downloads/anna/messages/456/def.mp4` |
| `true` | `downloads/anna/pictures/123_abc.jpg`<br>`downloads/anna/videos/456_def.mp4` |

The number is the ID of the post or message.

`ofdl sort` looks for the files in the [download folder](#local). It moves only
files that OFDL downloaded, and never over another file. You can run it again at
any time.

### Organizing

0. First, organize Performers:
   ```bash
   ofdl stash subscriptions
   ```
0. Next, organize up to 1,000 unorganized Scenes and Images:
   ```bash
   ofdl stash media
   ```
0. Or, now that you're familiar with it, just scrape both:
   ```bash
   ofdl stash
   ```

# Changes from the original

Modified in December 2026, starting from v0.1.8.

Fixes by [cloakedkeys](https://github.com/cloakedkeys), proposed to the original
in pull requests [11](https://github.com/ofdl/ofdl/pull/11) to
[15](https://github.com/ofdl/ofdl/pull/15):

- It builds with current versions of Go.
- Requests are signed with up-to-date rules, so OnlyFans accepts them.
- Media links are read from where OnlyFans puts them now.
- Error pages aren't saved as media, and failed requests are reported.

Added in this copy:

- `ofdl auth` works with current versions of Chrome and finds the login cookies.
- One failed download doesn't stop the others.
- Scraping again refreshes expired links of media that is still to be downloaded.
- Downloads that finish at the same time are all recorded, so none is repeated.
- `ofdl selfupdate` uses the releases of this repository.
- `ofdl download` follows the picks in `ofdl subs` too, and `--user` names users
  for a single run.
- `ofdl sort` puts videos and pictures in separate folders, including the ones you
  already have.

If you have an `ofdl.yaml` or `ofdl.sqlite` from the original, start with new
ones. The old settings point to outdated signing rules, and the old database can
contain media without links.

# Thanks

Thanks to the author of [ofdl/ofdl](https://github.com/ofdl/ofdl), and to
[cloakedkeys](https://github.com/cloakedkeys) for the fixes above.

Thanks to [DIGITALCRIMINALS](https://github.com/DIGITALCRIMINALS) for
maintaining dynamic parameters.
