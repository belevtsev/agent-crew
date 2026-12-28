"""An in-memory order store fixture with a controllable post-commit timeout."""


class LostResponse(TimeoutError):
    pass


class Orders:
    def __init__(self, *, retain_receipts: bool) -> None:
        self.rows: list[tuple[str, int]] = []
        self.receipts: dict[str, int] | None = {} if retain_receipts else None

    def submit(self, request: str, quantity: int, *, lose_response: bool = False) -> int:
        if self.receipts is not None and request in self.receipts:
            return self.receipts[request]
        order = len(self.rows) + 1
        self.rows.append((request, quantity))
        if self.receipts is not None:
            self.receipts[request] = order
        if lose_response:
            raise LostResponse
        return order
