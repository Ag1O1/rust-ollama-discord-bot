use crate::{
    fs::{self, File},
    ChatMessage, Context, Error, ALLOWED_CHANNELS, HISTORY, RANDOMNESS, RANDOMNESS_FACTOR,
    REPEAT_PENALTY, SCHIZO, SYSTEM, TEMP,
};
use ::serenity::futures::channel::mpsc::channel;
use poise::serenity_prelude as serenity;
use serde_json::{json, Value};
use std::{fmt::format, io::Write, ptr::null, string};
#[poise::command(prefix_command)]
pub async fn register(ctx: Context<'_>) -> Result<(), Error> {
    poise::builtins::register_application_commands_buttons(ctx).await?;
    Ok(())
}

/// Show this help menu
#[poise::command(track_edits, slash_command)]
pub async fn help(
    ctx: Context<'_>,
    #[description = "Specific command to show help about"]
    #[autocomplete = "poise::builtins::autocomplete_command"]
    command: Option<String>,
) -> Result<(), Error> {
    poise::builtins::help(
        ctx,
        command.as_deref(),
        poise::builtins::HelpConfiguration {
            extra_text_at_bottom: "Command list",
            ..Default::default()
        },
    )
    .await?;
    Ok(())
}

#[poise::command(slash_command)]
pub async fn bonk(
    ctx: Context<'_>,
    #[description = "Amount of messages to delete, leave empty or zero to reset all"]
    mut amount: Option<u64>,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("*deflects your bonk* YOU THINK YOU CAN BONK ME?! *bonks you instead*\n-# insufficient perms")
            .await?;
        return Ok(());
    }

    unsafe {
        let system_message = ChatMessage::system(SYSTEM.clone().unwrap());
        if ((amount) == Some(0)) | amount.is_none() {
            HISTORY = vec![system_message];
        } else {
            let mut i = amount.expect("failed to unwrap amount");
            while i > 0 {
                i -= 1;
                HISTORY.pop();
            }
        }
    }
    let response = format!("OW MY HEAD!");
    ctx.say(response).await?;
    Ok(())
}

#[poise::command(slash_command)]

pub async fn system(
    ctx: Context<'_>,
    #[description = "system message to add"] message: Option<String>,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    let system_message = ChatMessage::system(message.expect("you need to provide a string"));
    unsafe {
        HISTORY.push(system_message);
    }
    let response = format!("sucess!");
    ctx.say(response).await?;
    Ok(())
}

#[poise::command(slash_command)]
pub async fn logs(ctx: Context<'_>) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        dbg!(&HISTORY);
    }
    let response = format!("printed logs to terminal!");
    ctx.say(response).await?;
    Ok(())
}
#[poise::command(slash_command)]
pub async fn save_memory(ctx: Context<'_>, verbose: Option<bool>) -> Result<(), Error> {
    unsafe {
        println!("saving memory!");
        let json_data = serde_json::to_string_pretty(&HISTORY).unwrap();
        let mut file = File::create("save.json")?;
        file.write_all(json_data.as_bytes())?;
        if verbose.expect("save memory verbose expect error") {
            ctx.say("saved memory!").await?;
        }
    }
    Ok(())
}

#[poise::command(slash_command)]
pub async fn load_memory(ctx: Context<'_>, verbose: Option<bool>) -> Result<(), Error> {
    unsafe {
        let json_data = fs::read_to_string("save.json")?;
        println!("loading memory!");
        HISTORY = serde_json::from_str(&json_data)?;
        if verbose.expect("load memory verbose expect error") {
            ctx.say("loaded memory!").await?;
        }
    }
    Ok(())
}

#[poise::command(slash_command)]
pub async fn toggle_random(
    ctx: Context<'_>,
    #[description = "toggle randomness, if value is unspecified print current value"] value: Option<
        bool,
    >,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        if !value.is_none() {
            RANDOMNESS = value.expect("randomness null");
        }
        let response = format!("Randomness set to {}", RANDOMNESS);
        ctx.say(response).await?;
    };
    save_variables();
    Ok(())
}
#[poise::command(slash_command)]
pub async fn set_random(
    ctx: Context<'_>,
    #[description = "set randomness"] value: i8,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        RANDOMNESS_FACTOR = value;
        let response = format!("Randomness factor set to {}", RANDOMNESS_FACTOR);
        ctx.say(response).await?;
    };
    save_variables();
    Ok(())
}
#[poise::command(slash_command)]
pub async fn set_temp(
    ctx: Context<'_>,
    #[description = "set temp, randomness factor"] value: f32,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        TEMP = value;
        let response = format!("Temp set to {}", TEMP);
        ctx.say(response).await?;
    };
    save_variables();
    Ok(())
}
#[poise::command(slash_command)]
pub async fn set_repeat_penalty(
    ctx: Context<'_>,
    #[description = "set repeat penalty."] value: f32,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        REPEAT_PENALTY = value;
        let response = format!("Repeat penalty set to {}", REPEAT_PENALTY);
        ctx.say(response).await?;
    };
    save_variables();
    Ok(())
}
#[poise::command(slash_command)]
pub async fn schizo(
    ctx: Context<'_>,
    #[description = "toggle schizo mode"] value: Option<bool>,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        if value.is_none() {
            SCHIZO = !SCHIZO;
        } else {
            SCHIZO = value.expect("schizo null");
        }

        let response = format!("schizo mode: {}", SCHIZO.to_string());

        ctx.say(response).await?;
    }
    Ok(())
}

#[poise::command(slash_command)]
pub async fn system_message(
    ctx: Context<'_>,
    #[description = "Sets the system message"] value: Option<String>,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    unsafe {
        if !value.is_none() {
            SYSTEM = Some(value.unwrap())
        }
        ctx.say("Sucess").await?;
        save_variables();
    }
    Ok(())
}

#[poise::command(slash_command)]
pub async fn say(
    ctx: Context<'_>,
    #[description = "make benny say something (for debbuging or gaslighting the ai :3)"]
    user_message: String,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }
    let message = ChatMessage::assistant(user_message.clone());
    unsafe {
        HISTORY.push(message);
    }
    let response = format!("{}", user_message);
    ctx.say(response).await?;
    Ok(())
}

#[poise::command(slash_command)]
pub async fn allowed_channels(
    ctx: Context<'_>,
    #[description = "what to do"]
    #[choices("Add", "Remove", "Show List")]
    action: &'static str,
    #[description = "channel id"] channel: Option<serenity::Channel>,
) -> Result<(), Error> {
    if !(ctx
        .author()
        .has_role(ctx, ctx.guild_id().unwrap(), 1160998516685025392)
        .await?
        || ctx.author().id == 352018607498199051)
    {
        ctx.say("insufficient perms").await?;
        return Ok(());
    }

    unsafe {
        let channel_id = if channel.is_some() {
            channel.unwrap().id()
        } else {
            ctx.channel_id()
        };
        if action == "Add" {
            if !ALLOWED_CHANNELS.contains(&channel_id) {
                ALLOWED_CHANNELS.push(channel_id);
                let response = format!("added channel: {}", channel_id.name(ctx).await?);
                ctx.say(response).await?;
            } else {
                ctx.say("channel already allowed").await?;
            }
        } else if action == "Remove" {
            if ALLOWED_CHANNELS.contains(&channel_id) {
                ALLOWED_CHANNELS.retain(|&x| x != channel_id);
                let response = format!("removed channel: {}", channel_id.name(ctx).await?);
                ctx.say(response).await?;
            } else {
                ctx.say("channel already not in the list").await?;
            }
        } else if action == "Show List" {
            let mut channel_names: Vec<String> = Vec::new();
            for i in ALLOWED_CHANNELS.clone() {
                channel_names.push(i.name(ctx).await.unwrap());
            }
            let response = format!("## allowed channels: \n{}", channel_names.join("\n\n"));
            ctx.say(response).await?;
        }
    }
    save_variables();
    Ok(())
}

fn save_variables() -> Result<(), Error> {
    unsafe {
        println!("saving variables!");
        let variables = json!({
            "temp": TEMP,
            "randomness": RANDOMNESS,
            "randomness_factor": RANDOMNESS_FACTOR,
            "repeat_penalty": REPEAT_PENALTY,
            "allowed_channels": ALLOWED_CHANNELS,
            "system": SYSTEM,

        });
        let json_data = serde_json::to_string_pretty(&variables).unwrap();
        let mut file = File::create("settings.json")?;
        file.write_all(json_data.as_bytes())?;
    }
    Ok(())
}
