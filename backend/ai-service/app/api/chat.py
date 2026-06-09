"""
AI Chat API
Provides conversational AI for shopping assistance
"""

from fastapi import APIRouter, HTTPException
from pydantic import BaseModel
from typing import List, Optional
from app.services.chat import chat_service

router = APIRouter()

class Message(BaseModel):
    role: str  # user, assistant, system
    content: str

class ChatRequest(BaseModel):
    messages: List[Message]
    user_id: Optional[int] = None
    context: Optional[dict] = None  # Shopping context (browsing history, cart, etc.)

class ChatResponse(BaseModel):
    message: str
    suggestions: Optional[List[str]] = None
    products: Optional[List[dict]] = None

@router.post("/", response_model=ChatResponse)
async def chat(request: ChatRequest):
    """
    AI conversational shopping assistant

    Example:
    - User: "推荐适合油皮的面霜"
    - AI: Returns recommendations with reasoning
    """
    try:
        response = await chat_service.process_chat(
            messages=[msg.dict() for msg in request.messages],
            user_id=request.user_id,
            context=request.context
        )
        return response
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/stream")
async def chat_stream(request: ChatRequest):
    """
    Streaming chat response for real-time user experience
    """
    # TODO: Implement SSE streaming
    pass
