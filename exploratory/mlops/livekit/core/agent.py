import os
import asyncio
from dotenv import load_dotenv

from livekit import agents
from livekit.agents import Agent, AgentSession
from livekit.plugins import google

# Load environment variables for local exploratory runs.
# Expected values include LIVEKIT_API_KEY, LIVEKIT_API_SECRET, and
# GOOGLE_APPLICATION_CREDENTIALS.
load_dotenv()

class Assistant(Agent):
    def __init__(self) -> None:
        super().__init__()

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

    await session.start(ctx.room)

    # Give an initial greeting after the agent joins the room.
    await session.say("Hello! How can I assist you today?")

    # Keep the entrypoint alive briefly while the session starts.
    await asyncio.sleep(1)


if __name__ == "__main__":
    agents.cli.run_app(agents.WorkerOptions(entrypoint_fnc=entrypoint))
