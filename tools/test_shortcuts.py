"""Check draft structure and variable references; this is not Apple runtime validation."""
import json
import plistlib
from generate_shortcuts import ROOT, LOCALES, MODES, workflow


def walk(value):
    yield value
    if isinstance(value, dict):
        for item in value.values():
            yield from walk(item)
    elif isinstance(value, list):
        for item in value:
            yield from walk(item)


count = 0
for language, locale in LOCALES.items():
    for shortcut_id in MODES:
        draft_path = ROOT / "shortcuts" / "unsigned" / language / (shortcut_id + ".shortcut")
        draft = plistlib.loads(draft_path.read_bytes())
        assert draft == workflow(shortcut_id, language), f"Regenerate the stale draft: {draft_path}"
        count += 1
        assert plistlib.loads(plistlib.dumps(draft)) == draft
        actions = draft["WFWorkflowActions"]
        seen = set()
        for action in actions:
            params = action["WFWorkflowActionParameters"]
            for node in walk(params):
                if isinstance(node, dict) and "OutputUUID" in node:
                    assert node["OutputUUID"] in seen, (language, shortcut_id, node)
            seen.add(params["UUID"])

        assert len(draft["WFWorkflowImportQuestions"]) == 2
        for index, question in enumerate(draft["WFWorkflowImportQuestions"], start=2):
            assert question["ActionIndex"] == index
            assert question["ParameterKey"] in actions[index]["WFWorkflowActionParameters"]
        assert actions[0]["WFWorkflowActionIdentifier"] == "is.workflow.actions.getwifi"
        wifi_params = actions[0]["WFWorkflowActionParameters"]
        assert wifi_params["WFNetworkDetailsNetwork"] == "Wi-Fi"
        assert wifi_params["WFWiFiDetail"] == "Network Name"
        wifi_check = actions[1]["WFWorkflowActionParameters"]
        assert wifi_check["WFCondition"] == 100
        assert wifi_check["WFInput"]["Variable"]["Value"]["OutputUUID"] == wifi_params["UUID"]
        assert any(
            action["WFWorkflowActionIdentifier"] == "is.workflow.actions.alert"
            and action["WFWorkflowActionParameters"]["WFAlertActionMessage"]["Value"]["string"] == locale["wifi_required"]
            for action in actions
        )
        assert "gettypeaction" not in json.dumps(draft)
        serialized = json.dumps(draft).lower()
        assert not any(word in serialized for word in ("authorization", "password", "contrase"))
        identifiers = [a["WFWorkflowActionIdentifier"] for a in actions]
        assert not any(i.endswith((".showresult", ".notification")) for i in identifiers)
        assert identifiers.count("is.workflow.actions.previewdocument") == (1 if shortcut_id == "save_iphone" else 0)
        assert identifiers[-2:] == ["is.workflow.actions.nothing", "is.workflow.actions.exit"]

        stack = []
        for action in actions:
            params = action["WFWorkflowActionParameters"]
            if action["WFWorkflowActionIdentifier"].endswith(".conditional"):
                group, flow_mode = params["GroupingIdentifier"], params["WFControlFlowMode"]
                if flow_mode == 0:
                    if params["WFCondition"] == 100:
                        assert "WFConditionalActionString" not in params
                    else:
                        variable_input = params["WFInput"]
                        assert variable_input["Type"] == "Variable"
                        variable = variable_input["Variable"]
                        assert variable["WFSerializationType"] == "WFTextTokenAttachment"
                        assert variable["Value"]["Type"] == "ActionOutput"
                        assert variable["Value"]["Aggrandizements"] == [
                            {"Type": "WFCoercionVariableAggrandizement",
                             "CoercionItemClass": "WFStringContentItem"}
                        ]
                        assert params["WFCondition"] == 4
                        assert params["WFConditionalActionString"] in ("text", "image")
                    stack.append(group)
                else:
                    assert stack and stack[-1] == group
                    if flow_mode == 2:
                        stack.pop()
        assert not stack

        requests = [i for i, a in enumerate(actions) if a["WFWorkflowActionIdentifier"].endswith(".downloadurl")]
        for i in requests:
            assert actions[i+1]["WFWorkflowActionParameters"]["WFDictionaryKey"] == "kind"

        questions = draft["WFWorkflowImportQuestions"]
        assert questions[0]["Text"] == locale["host_question"]
        assert questions[1]["Text"] == locale["port_question"]
        assert draft["WFWorkflowName"] == locale["names"][shortcut_id]

        if shortcut_id == "save_iphone":
            name_index = identifiers.index("is.workflow.actions.setitemname")
            save_index = identifiers.index("is.workflow.actions.documentpicker.save")
            name_params = actions[name_index]["WFWorkflowActionParameters"]
            save_params = actions[save_index]["WFWorkflowActionParameters"]
            assert name_params["WFName"] == "clipboard"
            assert save_params["WFInput"]["Value"]["OutputUUID"] == name_params["UUID"]
            assert "is.workflow.actions.getparentdirectory" not in identifiers
            assert "is.workflow.actions.openin" not in identifiers
assert count == 8
print("8 shortcut drafts: English and Spanish metadata, plist structure and action references are valid.")
