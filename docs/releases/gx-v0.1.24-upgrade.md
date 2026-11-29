# Upgrade to Shaiya GX gx-v0.1.24

1. Shut down the client and GX Server. Make a consistent backup of your
   runtime database and save your local settings. See [server backups](../server.md#back-up-and-restore).
2. Extract the new `.tar.gz` build into a fresh writable directory. Keep
   Client and Server contents together and retain the supplied font pack.
3. Restore your runtime database and local settings into the new server
   installation. Keep the shipped SQLite seed in `Server/data/`.
4. Install loose client data compatible with the supplied server geometry.
   If you change map content, export compatible geometry in GX Studio or
   use [the map builder](../server.md#updating-geometry-for-one-map).
5. Start GX Server and confirm that your account and characters load before
   retiring the previous installation.

See the [portable guide](../client-portable.md). Release archives contain
the public binaries and server data. Install the game artwork from your
own compatible loose client data.
