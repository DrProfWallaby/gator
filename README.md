# Gator the Blog Aggregator
This funny little program was an exercise in working with PostgreSQL. You provide RSS links and it will find posts from those feeds and print them directly in your CLI.

# Requirements
## Install the following:

### PostgreSQL v15 or later
**macOS** using brew:

`brew install postgresql@15`

**Linux / WSL (Debian)**:

`sudo apt update`

`sudo apt install postgresql postgresql-contrib`

You might also need to update the password for PostgreSQL:

`sudo passwd postgres`

You can use whatever you'd like for the password, but I just used **postgres** (It's a local database I know it's unsafe).

You can run to make sure the install was successful:

`psql --version`


### Go
The instructions to install Go are here: https://go.dev/doc/install

# Setup
## Installation
Navigate to the root of the project folder in whatever CLI you're using and type:

`go install`

That will let you run it from anywhere in your CLI.

## Config
You will need a config file in your home directory. I named mine *.gatorconfig.json*. You can name yours what ever you want but it needs to be a JSON file. Once that's made you need to put the following body in it:

```
{
    "db_url": "postgres://postgres:postgres@localhost:5432/gator?sslmode=disable"
}
```

If you made your username or password something other than postgres you will have to reflect those changes here.

Once all of that is done you should be able to just type "gator <command> <argument(s)>". Speaking of commands...

# Usage
## Commands
### Login
**Usage:** `gator login <username>`

Changes the current user to the username provided.
### Register
**Usage:** `gator register <username>`

Adds the provided username as a user that can login.
### Reset
# **WARNING: Run at your own risk!**
**Usage:** `gator reset`

Resets all databases. It does not double check. Probably best to just not run this one.
### Users
**Usage:** `gator users`

Shows all users.
### Agg
**Usage:** `gator agg <duration>`

Gator will check all the feeds in the database for new posts.
### AddFeed
**Usage:** `gator addfeed <name> <url>`

Adds an RSS feed to the database.
### Feeds
**Usage:** `gator feeds`

Shows all feeds in the database.
### Follow
**Usage:** `gator follow <url>`

The current user will now get posts from the provided url.
### Following
**Usage:** `gator following`

Shows all feeds the current user is following.
### Unfollow
**Usage:** `gator unfollow <url>`

The current user will no longer get posts from the provided url.
### Browse
**Usage:** `gator browse <limit>`

Prints the title, link and description of all posts (sorted by most recent) in the CLI. Default limit is 2 if none is provided.