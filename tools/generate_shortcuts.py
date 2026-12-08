"""Prepare the localized Apple Shortcuts drafts distributed with iClipboard."""
from copy import deepcopy
from pathlib import Path
import plistlib
from uuid import UUID, uuid4, uuid5

ROOT = Path(__file__).resolve().parents[1]
MODES = ("send", "receive", "save_pc", "save_iphone")
LOCALES = {
    "en": {
        "wifi_required": "Turn on Wi-Fi and connect this iPhone or iPad to the same network as the computer, then run the shortcut again.",
        "host_question": "Computer IP address or mDNS name (no http:// or port; use brackets for IPv6)",
        "port_question": "iClipboard server port",
        "names": {
            "send": "Send to PC - iClipboard",
            "receive": "Get from PC - iClipboard",
            "save_pc": "Save on PC - iClipboard",
            "save_iphone": "Save on iPhone - iClipboard",
        },
    },
    "es": {
        "wifi_required": "Activa el Wi-Fi y conecta el iPhone o iPad a la misma red que el ordenador. Después, vuelve a ejecutar el atajo.",
        "host_question": "IP o nombre mDNS del ordenador (sin http:// ni puerto; para IPv6 usa [dirección])",
        "port_question": "Puerto del servidor iClipboard",
        "names": {
            "send": "Enviar al PC - iClipboard",
            "receive": "Obtener del PC - iClipboard",
            "save_pc": "Guardar en el PC - iClipboard",
            "save_iphone": "Guardar en el iPhone - iClipboard",
        },
    },
}


def new_action(name, parameters):
    parameters = deepcopy(parameters)
    parameters["UUID"] = str(uuid4()).upper()
    return {
        "WFWorkflowActionIdentifier": "is.workflow.actions." + name,
        "WFWorkflowActionParameters": parameters,
    }


def wifi_condition_input(output_uuid):
    return {
        "Type": "Variable",
        "Variable": {
            "Value": {
                "Type": "ActionOutput",
                "OutputUUID": output_uuid,
                "Aggrandizements": [
                    {
                        "Type": "WFCoercionVariableAggrandizement",
                        "CoercionItemClass": "WFStringContentItem",
                    }
                ],
            },
            "WFSerializationType": "WFTextTokenAttachment",
        },
    }


def text_token(value):
    return {
        "Value": {"string": value, "attachmentsByRange": {}},
        "WFSerializationType": "WFTextTokenString",
    }


def add_wifi_preflight(draft, language):
    actions = draft["WFWorkflowActions"]
    if actions and actions[0]["WFWorkflowActionIdentifier"] == "is.workflow.actions.getwifi":
        return

    wifi = new_action(
        "getwifi",
        {"WFNetworkDetailsNetwork": "Wi-Fi", "WFWiFiDetail": "Network Name"},
    )
    group = str(uuid4()).upper()
    condition = new_action(
        "conditional",
        {
            "WFControlFlowMode": 0,
            "GroupingIdentifier": group,
            "WFInput": wifi_condition_input(wifi["WFWorkflowActionParameters"]["UUID"]),
            "WFCondition": 100,
        },
    )
    otherwise = new_action(
        "conditional", {"WFControlFlowMode": 1, "GroupingIdentifier": group}
    )
    alert = new_action(
        "alert",
        {
            "WFAlertActionTitle": "iClipboard",
            "WFAlertActionMessage": text_token(LOCALES[language]["wifi_required"]),
            "WFAlertActionCancelButtonShown": False,
        },
    )
    stop_on_no_wifi = new_action("exit", {})
    end_condition = new_action(
        "conditional", {"WFControlFlowMode": 2, "GroupingIdentifier": group}
    )

    draft["WFWorkflowActions"] = [wifi, condition] + actions + [
        otherwise,
        alert,
        stop_on_no_wifi,
        end_condition,
        new_action("nothing", {}),
        new_action("exit", {}),
    ]
    for question in draft.get("WFWorkflowImportQuestions", []):
        question["ActionIndex"] += 2


def action_output(action):
    return {
        "Value": {
            "Type": "ActionOutput",
            "OutputUUID": action["WFWorkflowActionParameters"]["UUID"],
        },
        "WFSerializationType": "WFTextTokenAttachment",
    }


def output_text(action, force_text=False):
    value = action_output(action)["Value"]
    if force_text:
        value["Aggrandizements"] = [
            {"Type": "WFCoercionVariableAggrandizement",
             "CoercionItemClass": "WFStringContentItem"}
        ]
    return {
        "Value": {"string": "\ufffc", "attachmentsByRange": {"{0, 1}": value}},
        "WFSerializationType": "WFTextTokenString",
    }


def prepare_url_transfer(draft):
    """Encode URL addresses as text; keep the original bytes for other content.

    Compare two Get Type results instead of hard-coding localized type names.
    The reference URL is a value only: no action opens or fetches it.
    """
    actions = draft["WFWorkflowActions"]
    clipboard = next(a for a in actions
                     if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.getclipboard")
    clipboard_uuid = clipboard["WFWorkflowActionParameters"]["UUID"]
    result_uuid = str(uuid5(UUID(clipboard_uuid), "iclipboard.url-as-text.v1")).upper()
    if any(a["WFWorkflowActionParameters"]["UUID"] == result_uuid for a in actions):
        return

    encoders = [(i, a) for i, a in enumerate(actions)
                if a["WFWorkflowActionIdentifier"] == "is.workflow.actions.base64encode"]
    if len(encoders) != 1:
        raise ValueError("An outgoing shortcut must have one original Base64 action.")
    encode_index, original_encode = encoders[0]
    if original_encode["WFWorkflowActionParameters"]["WFInput"] != action_output(clipboard):
        raise ValueError("The original Base64 action must encode the clipboard directly.")
    request = actions[encode_index + 1]
    request_params = request["WFWorkflowActionParameters"]
    if (request["WFWorkflowActionIdentifier"] != "is.workflow.actions.downloadurl"
            or request_params.get("WFRequestVariable") != action_output(original_encode)):
        raise ValueError("The upload must use the original Base64 action's output.")

    actual_type = new_action("getitemtype", {"WFInput": action_output(clipboard)})
    reference_url = new_action("url", {"WFURLActionURL": "https://example.invalid/"})
    reference_type = new_action("getitemtype", {"WFInput": action_output(reference_url)})
    group = str(uuid4()).upper()
    condition = new_action("conditional", {
        "WFControlFlowMode": 0,
        "GroupingIdentifier": group,
        "WFInput": wifi_condition_input(actual_type["WFWorkflowActionParameters"]["UUID"]),
        "WFCondition": 4,
        "WFConditionalActionString": output_text(reference_type),
    })
    url_text = new_action("gettext", {"WFTextActionText": output_text(clipboard, force_text=True)})
    text_encode = new_action("base64encode", {
        "WFInput": action_output(url_text),
        "WFEncodeMode": "Encode",
        "WFBase64LineBreakMode": "None",
    })
    otherwise = new_action("conditional", {"WFControlFlowMode": 1, "GroupingIdentifier": group})
    result = new_action("conditional", {"WFControlFlowMode": 2, "GroupingIdentifier": group})
    result["WFWorkflowActionParameters"]["UUID"] = result_uuid
    replacement = [actual_type, reference_url, reference_type, condition,
                   url_text, text_encode, otherwise, original_encode, result]
    actions[encode_index:encode_index + 1] = replacement
    request_params["WFRequestVariable"] = action_output(result)
    for question in draft.get("WFWorkflowImportQuestions", []):
        if question["ActionIndex"] >= encode_index:
            question["ActionIndex"] += len(replacement) - 1


def prepare_text_file(draft):
    actions = draft["WFWorkflowActions"]
    unsupported = {
        "is.workflow.actions.getparentdirectory",
        "is.workflow.actions.openin",
    }
    actions[:] = [
        action for action in actions
        if action["WFWorkflowActionIdentifier"] not in unsupported
    ]

    name_actions = [
        action for action in actions
        if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.setitemname"
    ]
    if len(name_actions) != 1:
        raise ValueError("The iPhone save shortcut must have one text filename action.")
    name_parameters = name_actions[0]["WFWorkflowActionParameters"]
    name_parameters["WFName"] = "clipboard"
    name_parameters.pop("WFDontIncludeFileExtension", None)

    save_actions = [
        action for action in actions
        if action["WFWorkflowActionIdentifier"] == "is.workflow.actions.documentpicker.save"
    ]
    if len(save_actions) != 1:
        raise ValueError("The iPhone save shortcut must have one Save File action.")
    saved_input = save_actions[0]["WFWorkflowActionParameters"]["WFInput"]
    if saved_input["Value"]["OutputUUID"] != name_parameters["UUID"]:
        raise ValueError("Save File must use the named plain-text output.")

def workflow(shortcut_id, language):
    if shortcut_id not in MODES or language not in LOCALES:
        raise ValueError(f"Unknown shortcut variant: {language}/{shortcut_id}")
    path = ROOT / "shortcuts" / "unsigned" / language / (shortcut_id + ".shortcut")
    draft = plistlib.loads(path.read_bytes())
    add_wifi_preflight(draft, language)
    draft["WFWorkflowName"] = LOCALES[language]["names"][shortcut_id]
    if shortcut_id in ("send", "save_pc"):
        prepare_url_transfer(draft)
    if shortcut_id == "save_iphone":
        prepare_text_file(draft)
    return draft


def main():
    for language in LOCALES:
        for shortcut_id in MODES:
            path = ROOT / "shortcuts" / "unsigned" / language / (shortcut_id + ".shortcut")
            draft = workflow(shortcut_id, language)
            path.write_bytes(plistlib.dumps(draft, fmt=plistlib.FMT_BINARY, sort_keys=False))
    print("Prepared all 8 English and Spanish shortcuts with a Wi-Fi preflight.")
    print("Outgoing URLs are encoded as text using a language-independent type comparison.")
    print("The iPhone text-save shortcut stores plain text as a .txt file.")


if __name__ == "__main__":
    main()