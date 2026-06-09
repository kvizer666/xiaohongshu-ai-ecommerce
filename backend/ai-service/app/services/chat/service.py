"""
Chat Service Implementation
"""

import os
from typing import List, Dict, Optional
from openai import AsyncOpenAI

class ChatService:
    def __init__(self):
        self.client = AsyncOpenAI(api_key=os.getenv("OPENAI_API_KEY"))
        self.model = "gpt-4-turbo-preview"

    async def process_chat(
        self,
        messages: List[Dict[str, str]],
        user_id: Optional[int] = None,
        context: Optional[dict] = None
    ) -> dict:
        """
        Process chat conversation with shopping context
        """
        # Build system prompt with context
        system_prompt = self._build_system_prompt(context)

        # Prepare messages
        full_messages = [
            {"role": "system", "content": system_prompt}
        ] + messages

        # Call OpenAI
        response = await self.client.chat.completions.create(
            model=self.model,
            messages=full_messages,
            temperature=0.7,
            max_tokens=500
        )

        ai_message = response.choices[0].message.content

        # Extract product recommendations if mentioned
        products = self._extract_products(ai_message, context)

        # Generate follow-up suggestions
        suggestions = self._generate_suggestions(ai_message)

        return {
            "message": ai_message,
            "suggestions": suggestions,
            "products": products
        }

    def _build_system_prompt(self, context: Optional[dict]) -> str:
        """Build system prompt with shopping context"""
        base_prompt = """你是小红书电商平台的AI购物助手。你的任务是：
1. 理解用户的购物需求
2. 根据用户的描述推荐合适的商品
3. 提供专业、友好的购物建议
4. 考虑用户的肤质、风格、预算等个性化因素

回答要求：
- 简洁明了，突出重点
- 给出具体的推荐理由
- 可以追问用户获取更多信息
"""

        if context:
            if context.get("browsing_history"):
                base_prompt += f"\n\n用户最近浏览: {context['browsing_history']}"
            if context.get("preferences"):
                base_prompt += f"\n\n用户偏好: {context['preferences']}"

        return base_prompt

    def _extract_products(self, message: str, context: Optional[dict]) -> List[dict]:
        """Extract mentioned products from AI response"""
        # TODO: Implement product extraction logic
        # This would parse the AI response and return product IDs
        return []

    def _generate_suggestions(self, message: str) -> List[str]:
        """Generate follow-up suggestions"""
        # Simple heuristics for follow-up questions
        suggestions = []

        if "推荐" in message or "适合" in message:
            suggestions.extend([
                "查看详细信息",
                "对比其他产品",
                "查看用户评价"
            ])
        elif "价格" in message:
            suggestions.extend([
                "查看优惠信息",
                "设置价格提醒",
                "查看历史价格"
            ])

        return suggestions[:3]  # Return top 3

# Singleton instance
chat_service = ChatService()
