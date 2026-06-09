"""
Product Recognition API
AI-powered image recognition for products
"""

from fastapi import APIRouter, File, UploadFile, HTTPException
from pydantic import BaseModel
from typing import List
from app.services.recognition import recognition_service

router = APIRouter()

class RecognizedProduct(BaseModel):
    name: str
    category: str
    description: str
    confidence: float
    attributes: dict  # color, brand, style, etc.

class RecognitionResponse(BaseModel):
    products: List[RecognizedProduct]
    image_description: str

@router.post("/image", response_model=RecognitionResponse)
async def recognize_from_image(file: UploadFile = File(...)):
    """
    Recognize products from an uploaded image

    Uses multimodal AI (GPT-4 Vision / Claude 3) to:
    1. Identify products in the image
    2. Extract attributes (color, style, brand)
    3. Generate searchable descriptions
    """
    try:
        if not file.content_type.startswith("image/"):
            raise HTTPException(status_code=400, detail="File must be an image")

        image_data = await file.read()
        result = await recognition_service.recognize_products(image_data)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

class TextRecognitionRequest(BaseModel):
    text: str  # User's description of what they want

class TextRecognitionResponse(BaseModel):
    parsed_query: str
    categories: List[str]
    attributes: dict
    suggested_keywords: List[str]

@router.post("/text", response_model=TextRecognitionResponse)
async def parse_text_query(request: TextRecognitionRequest):
    """
    Parse natural language shopping query

    Example:
    Input: "想买一件适合夏天穿的防晒衣"
    Output: {
        "categories": ["服装", "防晒"],
        "attributes": {"season": "夏天", "purpose": "防晒"},
        "suggested_keywords": ["防晒衣", "夏季", "轻薄"]
    }
    """
    try:
        result = await recognition_service.parse_text_query(request.text)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
