import os
import asyncio
from dotenv import load_dotenv

from livekit import agents
from livekit.agents import Agent, AgentSession
from livekit.plugins import google

# Load environment variables from .env file
# Ensure you have LIVEKIT_API_KEY, LIVEKIT_API_SECRET, and GOOGLE_APPLICATION_CREDENTIALS set
load_dotenv()

class Assistant(Agent):
    # Use the correct __init__ method for a class constructor
    def __init__(self) -> None:
        super().__init__()
        # You can set initial instructions here if needed by the agent logic
        # self.initial_instructions = "You are a helpful voice AI assistant."

async def entrypoint(ctx: agents.JobContext):
    """
    This is the entrypoint for the agent. The agent will join the room,
    and then wait for a user to join.
    """
    llm = google.beta.realtime.RealtimeModel(
        model="gemini-2.0-flash-exp", # NOTE: This is an experimental model name. Confirm it's correct.
        voice="Puck",
        temperature=0.8,
    )

    session = AgentSession(
        llm=llm,
        agent=Assistant(),
    )

    # The agent will connect to the room specified in the job request (ctx.room)
    await session.start(ctx.room)

    # Give an initial greeting after the agent has joined the room.
    # The 'say' method uses both TTS to speak and publishes the text to the data channel.
    await session.say("Hello! How can I assist you today?")

    # The session will now run until the job is complete or the agent disconnects.
    await asyncio.sleep(1) # Keep the entrypoint alive briefly while the session runs


# Use the standard Python entry point check
if __name__ == "__main__":
    # The WorkerOptions needs the entrypoint function, not a coroutine
    agents.cli.run_app(agents.WorkerOptions(entrypoint_fnc=entrypoint))