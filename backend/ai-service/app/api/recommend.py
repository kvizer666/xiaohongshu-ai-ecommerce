"""
Recommendation API
AI-powered product recommendations
"""

from fastapi import APIRouter, HTTPException
from pydantic import BaseModel
from typing import List, Optional
from app.services.recommend import recommend_service

router = APIRouter()

class RecommendRequest(BaseModel):
    user_id: int
    category: Optional[str] = None
    limit: int = 10
    context: Optional[dict] = None  # User behavior, preferences

class ProductRecommendation(BaseModel):
    product_id: int
    name: str
    score: float
    reason: str  # AI-generated reason for recommendation

class RecommendResponse(BaseModel):
    recommendations: List[ProductRecommendation]
    strategy: str  # collaborative, content-based, hybrid

@router.post("/", response_model=RecommendResponse)
async def get_recommendations(request: RecommendRequest):
    """
    Get personalized product recommendations

    Strategies:
    1. Collaborative Filtering: Similar users' preferences
    2. Content-Based: Product similarity
    3. Hybrid: Combine multiple strategies
    """
    try:
        result = await recommend_service.get_recommendations(
            user_id=request.user_id,
            category=request.category,
            limit=request.limit,
            context=request.context
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

class SimilarProductsRequest(BaseModel):
    product_id: int
    limit: int = 10

@router.post("/similar", response_model=List[ProductRecommendation])
async def get_similar_products(request: SimilarProductsRequest):
    """
    Find similar products using embeddings
    """
    try:
        result = await recommend_service.find_similar_products(
            product_id=request.product_id,
            limit=request.limit
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

class TrendAnalysisResponse(BaseModel):
    trending_categories: List[dict]
    trending_keywords: List[str]
    insights: str  # AI-generated insights

@router.get("/trends", response_model=TrendAnalysisResponse)
async def get_trends():
    """
    Analyze trending products and categories (for buyers)
    """
    try:
        result = await recommend_service.analyze_trends()
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
