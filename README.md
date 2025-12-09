# Go Discord Bot

The goal of this project is to build a playground where I can experiment with Go code using [Discord.go](https://github.com/bwmarrin/discordgo) to interact with users in a discord server receiving message input (!commands) and running some script based on the commands given. This is a slightly more challenging method than creating a terminal app as the app state needs to take into consideration that multiple users could be interacting with the bot at a given moment. This app will grow as I experiment with different code scripts.

## Current functions

Presently the bot reacts to the following commands:

- _!help_ - Outputs an embed object detailing available bot commands
- _!hello_ - Replies to the user to say hello.
- _!roll_ - Rolls a d20 unless dice notation is specified. i.e. !roll 3d6 will roll 3 dice with 6 sides.
