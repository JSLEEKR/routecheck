from fastapi import FastAPI, APIRouter

app = FastAPI()
router = APIRouter(prefix="/items")

@app.get("/users")
def list_users():
    return []

@app.post("/users")
def create_user():
    return {}

@app.get("/users/{user_id}")
def get_user(user_id: int):
    return {}

@app.put("/users/{user_id}")
def update_user(user_id: int):
    return {}

@app.delete("/users/{user_id}")
def delete_user(user_id: int):
    return {}

# Conflict: different param name
@app.get("/users/{id}")
def get_user_by_id(id: int):
    return {}

# Router routes
@router.get("/")
def list_items():
    return []

@router.post("/")
def create_item():
    return {}

@router.get("/{item_id}")
def get_item(item_id: int):
    return {}

# Duplicate
@router.get("/{item_id}")
def get_item_duplicate(item_id: int):
    return {}

# api_route with multiple methods
@app.api_route("/multi", methods=["GET", "POST"])
def multi_handler():
    return {}

app.include_router(router, prefix="/api/v1")
