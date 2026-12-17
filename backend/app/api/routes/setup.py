"""Ручки настройки: справочник, разметка колонок, настройки анализа."""

from fastapi import APIRouter, HTTPException, status

from app.api.dependencies import CurrentSession, PreparedSession
from app.api.schemas import (
    MappingRequest,
    Options,
    PreparedData,
    SettingsApplied,
    SettingsRequest,
)
from app.operation_error import OperationError
from app.session_mapping import apply_mapping
from app import session_settings

router = APIRouter(tags=["настройка"])

@router.get("/options", summary="Справочник: роли колонок, страны")
def get_options() -> Options:
    return session_settings.get_options()


@router.put("/session/mapping", summary="Разметить колонки")
def set_mapping(request: MappingRequest, session: CurrentSession) -> PreparedData:
    """Роли колонок -> очистка -> события. Прежние настройки и посчитанное сбрасываются."""
    try:
        result = apply_mapping(session, request.mapping)
    except ValueError as error:  # нет колонки в файле, нет даты, одна роль у двух колонок...
        raise HTTPException(status.HTTP_400_BAD_REQUEST, str(error)) from None
    return PreparedData.model_validate(result)


@router.put("/session/settings", summary="Настройки анализа")
def set_settings(request: SettingsRequest, session: PreparedSession) -> SettingsApplied:
    try:
        return session_settings.set_settings(request, session)
    except OperationError as error:
        raise HTTPException(error.status, error.detail) from None
