"""
AI Service Main Application
Provides AI-powered features for the e-commerce platform
"""

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from app.api import chat, recognition, recommend

app = FastAPI(
    title="XHS AI Service",
    description="AI-powered services for e-commerce platform",
    version="1.0.0"
)

# CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Include routers
app.include_router(chat.router, prefix="/api/chat", tags=["Chat"])
app.include_router(recognition.router, prefix="/api/recognition", tags=["Recognition"])
app.include_router(recommend.router, prefix="/api/recommend", tags=["Recommend"])

@app.get("/")
async def root():
    return {"message": "XHS AI Service is running"}

@app.get("/health")
async def health():
    return {"status": "ok"}
